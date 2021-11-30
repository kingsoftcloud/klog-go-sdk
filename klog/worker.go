package klog

import (
	"context"
	"fmt"
	"gitee.com/klogsdk/klog-go-sdk/internal"
	"gitee.com/klogsdk/klog-go-sdk/internal/apierr"
	pb "gitee.com/klogsdk/klog-go-sdk/protobuf"
	"gitee.com/klogsdk/klog-go-sdk/service"
	"github.com/golang/protobuf/proto"
	"net/url"
	"sync"
	"time"
	"unicode/utf8"
)

type event struct {
	seqNo uint64
	log   *pb.Log
}

type worker struct {
	projectName string
	logPoolName string
	service     *service.Service
	options     *ClientOptions
	rateLimiter *internal.RateLimit
	downSampler *internal.DownSampler

	ch          chan *event
	lastSendAt  time.Time
	idBuf       []uint64
	buf         []*pb.Log
	bufSize     int
	wg          *sync.WaitGroup
	ctx         context.Context
	cancel      context.CancelFunc
	flushCh     chan struct{}
	flushOverCh chan struct{}
	status      *Status
}

func newWorker(options *ClientOptions, s *service.Service, projectName, logPoolName string) *worker {
	if options.MaxRetries == 0 {
		options.MaxRetries = 5000
	} else if options.MaxRetries < 0 {
		// -1时，不重试
		options.MaxRetries = 0
	}

	if options.QueueSize <= 0 {
		options.QueueSize = 2048
	}

	// 初始化worker
	ctx, cancel := context.WithCancel(context.Background())
	w := &worker{
		projectName: projectName,
		logPoolName: logPoolName,
		service:     s,
		options:     options,
		ch:          make(chan *event, options.QueueSize),
		buf:         make([]*pb.Log, 0),
		lastSendAt:  time.Now(),
		wg:          new(sync.WaitGroup),
		ctx:         ctx,
		cancel:      cancel,
		flushCh:     make(chan struct{}, 1),
		flushOverCh: make(chan struct{}, 1),
		status:      new(Status),
	}

	if options.RateLimit > 0 {
		w.rateLimiter = internal.NewRateLimit(options.RateLimit, 10)
	}
	if options.DownSampleRate > 0 {
		w.downSampler = internal.NewDownSampler(options.DownSampleRate)
	}

	go w.run()
	return w
}

func (o *worker) logger() service.Logger {
	return o.service.Config.Logger
}

func (o *worker) push(log *pb.Log) uint64 {

	if o.downSampler != nil && !o.downSampler.Ok() {
		// 被降采样，抛弃这条日志
		o.logger().Debugf("klog.worker.push: down sampled, drop 1 log, project=%s, pool=%s", o.projectName, o.logPoolName)
		return 0
	}

	ev := &event{
		seqNo: service.GetSeqNo(),
		log:   log,
	}

	if o.options.DropWhenQueueIsFull {
		select {
		case o.ch <- ev:
			return ev.seqNo
		default:
			// 队列满，且不等待，抛弃这条日志
			o.logger().Debugf("klog.worker.push: queue if full, drop 1 log, project=%s, pool=%s", o.projectName, o.logPoolName)
			return 0
		}
	} else {
		o.ch <- ev
	}
	return ev.seqNo
}

// 调用Stop()之后，worker等待当前发送请求完成，然后停止。
func (o *worker) stop() {
	o.cancel()
	o.wg.Wait()
}

func (o *worker) flush() {
	o.flushCh <- struct{}{}
	<-o.flushOverCh
}

func (o *worker) run() {
	o.wg.Add(1)
	defer func() {
		o.logger().Infof("klog.worker.run: worker stopped, project=%s, pool=%s", o.projectName, o.logPoolName)
		o.wg.Done()
	}()
	o.logger().Infof("klog.worker.run: worker started, project=%s, pool=%s", o.projectName, o.logPoolName)

	o.status.StartedAt = time.Now().In(service.BeijingZone).Format("2006-01-02T15:04:05.000+0800")

	ticker := time.NewTicker(time.Duration(200) * time.Millisecond)
	for {
		select {
		case <-o.ctx.Done():
			return
		case ev := <-o.ch:

			// 如果限速
			if o.rateLimiter != nil {
				o.rateLimiter.Wait()
			}

			// 检查这条日志
			if err := o.checkLog(ev.log); err != nil {
				o.doCallback(ev.log, ev.seqNo, o.projectName, o.logPoolName, err)
				continue
			}

			size := proto.Size(ev.log)
			if size+o.bufSize > MaxLogGroupSize {
				// 这条log与buf中的log size之和，超过限制，需要先把buf中的发送出去
				o.send()
			}

			// 处理这条log
			o.buf = append(o.buf, ev.log)
			o.idBuf = append(o.idBuf, ev.seqNo)
			o.bufSize += size
			if o.bufSize >= LogGroupSizeToSend || len(o.buf) >= MaxBulkSize {
				o.send()
			}
		case <-ticker.C:
			if time.Now().Sub(o.lastSendAt) > time.Duration(2)*time.Second && len(o.buf) > 0 {
				o.send()
			}
		case <-o.flushCh:
			if len(o.ch) > 0 {
				time.Sleep(time.Duration(2) * time.Millisecond)
				o.flushCh <- struct{}{}
			} else {
				if len(o.buf) > 0 {
					o.send()
				}
				o.flushOverCh <- struct{}{}
			}
		}
	}
}

func (o *worker) send() {
	var retried int
	var err error
	defer func() {
		o.status.TotalSize += o.status.LastSize
		o.status.TotalLogs += o.status.LastLogs
		o.status.TotalBatches++
		o.status.CurError = ""
		o.status.CurRetried = 0

		for i := range o.buf {
			o.doCallback(o.buf[i], o.idBuf[i], o.projectName, o.logPoolName, err)
		}
		o.bufSize = 0
		o.buf = o.buf[:0]
		o.idBuf = o.idBuf[:0]
		o.lastSendAt = time.Now()
	}()

	o.status.LastSize = int64(o.bufSize)
	o.status.LastLogs = int64(len(o.buf))

	lg := &pb.LogGroup{Logs: o.buf}
	for {
		if retried > 0 {
			o.status.LastRetried = int64(retried)
			o.status.LastRetriedAt = time.Now().In(service.BeijingZone).Format("2006-01-02T15:04:05.000+0800")
		}
		o.status.CurRetried = int64(retried)

		// 发送请求
		o.logger().Debugf("klog.worker.Send: sending %d logs, project=%s, pool=%s", len(lg.Logs), o.projectName, o.logPoolName)

		err = o.putLogs(lg, o.projectName, o.logPoolName)
		if err == nil {
			// 成功
			o.status.LastSucceededAt = time.Now().In(service.BeijingZone).Format("2006-01-02T15:04:05.000+0800")
			return
		}

		o.status.CurError = err.Error()
		o.status.LastError = o.status.CurError
		o.status.LastErrorAt = time.Now().In(service.BeijingZone).Format("2006-01-02T15:04:05.000+0800")

		if IsError(err, UserNotExist) || IsError(err, ProjectOrLogPoolNotExist) {
			// 用户未开通kLog或日志池不存在
			if o.options.DropIfPoolNotExists {
				// 根据用户配置，丢弃但标记成功
				o.logger().Infof("klog.worker.send: logPool not exists, dropped, project=%s, pool=%s", o.projectName, o.logPoolName)
				return
			}
		}

		if retried >= o.options.MaxRetries {
			break
		}
		o.logger().Warnf("klog.worker.Send: sleep then retry, project=%s, pool=%s, err=%s", o.projectName, o.logPoolName, err.Error())

		// 其他问题都需要重试
		timer := service.MakeRandomTimer(retried)
		select {
		case <-timer.C:
			retried++
			o.status.TotalRetried++
			continue
		case <-o.ctx.Done():
			// 收到停止信号
			o.logger().Infof("klog.worker.Send: cancel received, stop retry, project=%s, pool=%s", o.projectName, o.logPoolName)
			return
		}
	}
	o.logger().Errorf("klog.worker.Send: max retries(%d times) reached, %d log drops, project=%s, pool=%s, err=%s", retried, len(lg.Logs), o.projectName, o.logPoolName, err.Error())
}

func (o *worker) doCallback(log *pb.Log, seqNo uint64, projectName string, logPoolName string, err error) {
	if o.options.Callback != nil {
		o.options.Callback(log, seqNo, projectName, logPoolName, err)
	}
}

// 调用 PutLogs API
func (o *worker) putLogs(input *pb.LogGroup, targetProject, targetLogPool string) error {
	params := &url.Values{}
	params.Add("ProjectName", targetProject)
	params.Add("LogPoolName", targetLogPool)

	data, err := proto.Marshal(input)
	if err != nil {
		return err
	}

	operation := &service.Operation{
		Name:   "PutLogs",
		Method: "POST",
		Path:   "/PutLogs",
		Params: params,
	}

	req := service.NewRequest(o.service, operation, data)
	err = req.Send()
	return err
}

func (o *worker) checkLog(log *pb.Log) error {
	size := proto.Size(log)
	if size > MaxLogSize {
		return apierr.New("MaxLogSizeExceeded", fmt.Sprintf("the size of this log[%d] should not be greater than is %d", size, MaxLogSize), nil)
	}

	contents := log.GetContents()
	if len(contents) > MaxKeyCount {
		return apierr.New(MaxKeyCountExceeded, fmt.Sprintf("the amount[%d] of keys in one log should not be greater than %d", len(contents), MaxKeyCount), nil)
	}
	for j := 0; j < len(contents); j++ {
		if !utf8.ValidString(contents[j].Key) {
			return apierr.New(InvalidUtf8InKey, fmt.Sprintf("invalid UTF-8 in key"), nil)
		}

		if !utf8.ValidString(contents[j].Value) {
			return apierr.New(InvalidUtf8InValue, fmt.Sprintf("invalid UTF-8 in value"), nil)
		}

		if len([]byte(contents[j].Key)) > MaxKeySize {
			return apierr.New(MaxKeySizeExceeded, fmt.Sprintf("the size[%d] of a key should not be greater than %d", len([]byte(contents[j].Key)), MaxKeySize), nil)
		}

		if len([]byte(contents[j].Value)) > MaxValueSize {
			return apierr.New(MaxValueSizeExceeded, fmt.Sprintf("the size[%d] of a value should not be greater than %d", len([]byte(contents[j].Value)), MaxValueSize), nil)
		}
	}
	return nil
}

func (o *worker) getStatus() *Status {
	o.status.CurQueueLen = int64(len(o.ch))
	return o.status
}
