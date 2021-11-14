package klog

import (
	"context"
	"fmt"
	"google.golang.org/protobuf/proto"
	"ksyun.com/cbd/klog-sdk/internal"
	"ksyun.com/cbd/klog-sdk/internal/apierr"
	pb "ksyun.com/cbd/klog-sdk/protobuf"
	"ksyun.com/cbd/klog-sdk/service"
	"sync"
	"time"
	"unicode/utf8"
)

const (
	MaxKeyCount        = 1000    // amount
	MaxKeySize         = 1 << 20 // byte
	MaxValueSize       = 1 << 20 // byte
	MaxBulkSize        = 4 << 10 // amount
	MaxLogSize         = 3000000 // byte
	MaxLogGroupSize    = 3000000 // byte
	LogGroupSizeToSend = 2000000 // byte
)

type AsyncClient struct {
	KLog        *Klog
	options     *AsyncClientOptions
	callback    func(*pb.Log, uint64, error)
	rateLimiter *internal.RateLimit
	downSampler *internal.DownSampler

	ch         chan *event
	lastSendAt time.Time
	idBuf      []uint64
	buf        []*pb.Log
	bufSize    int
	wg         *sync.WaitGroup
	ctx        context.Context
	cancel     context.CancelFunc
}

type AsyncClientOptions struct {
	ProjectName string
	LogPoolName string

	// Callback: 每条日志在发送成功或丢弃时调用。
	// log: 日志数据
	// seqNo: 日志顺序号
	// err: nil表示发送成功。非nil表示错误，并且该条日志被丢弃。
	Callback func(log *pb.Log, seqNo uint64, err error)

	DropIfPoolNotExists bool
	QueueSize           int
	DropWhenQueueIsFull bool
	RateLimit           int
	DownSampleRate      float64

	// 异步客户端的额外最大重试次数，默认为 20000次
	// 由于异步客户端调用的是同步客户端，而同步客户端本身已具备重试策略，
	// 所以异步客户端的实际重试次数等于 ExtraMaxRetries + 重试次数(MaxRetries)
	ExtraMaxRetries int
}

type event struct {
	seqNo uint64
	log   *pb.Log
}

// NewAsyncClient 新建异步发送客户端
func NewAsyncClient(options *AsyncClientOptions, kLogConfig *service.Config) *AsyncClient {
	ctx, cancel := context.WithCancel(context.Background())

	if options.ExtraMaxRetries <= 0 {
		options.ExtraMaxRetries = 20000
	}

	if options.QueueSize <= 0 {
		options.QueueSize = 2048
	}

	c := &AsyncClient{
		KLog:       New(kLogConfig),
		callback:   options.Callback,
		ch:         make(chan *event, options.QueueSize),
		buf:        make([]*pb.Log, 0),
		lastSendAt: time.Now(),
		wg:         new(sync.WaitGroup),
		ctx:        ctx,
		cancel:     cancel,
	}

	if options.RateLimit > 0 {
		c.rateLimiter = internal.NewRateLimit(options.RateLimit, 10)
	}
	if options.DownSampleRate > 0 {
		c.downSampler = internal.NewDownSampler(options.DownSampleRate)
	}

	go c.run()
	return c
}

// PushLog 异步发送一条log，返回这条log的seq no.。
// seq no.用来在callback中跟踪发送情况。
// seq no.只在进程内有效。
func (o *AsyncClient) PushLog(log *pb.Log) uint64 {

	if o.downSampler != nil && !o.downSampler.Ok() {
		// 被降采样，抛弃这条日志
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
			return 0
		}
	} else {
		o.ch <- ev
	}
	return ev.seqNo
}

// 停止发送。
// 调用Stop()之后，AsyncClient等待当前发送请求完成，然后停止。
func (o *AsyncClient) Stop(wait bool) {
	o.cancel()
	if wait {
		o.wg.Wait()
	}
}

func (o *AsyncClient) run() {
	o.wg.Add(1)
	defer o.wg.Done()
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

			// 检查
			if err := CheckLog(ev.log); err != nil {
				o.doCallback(ev.log, ev.seqNo, err)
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
		}
	}
}

func (o *AsyncClient) send() {
	var retried int
	var err error
	defer func() {
		for i := range o.buf {
			o.doCallback(o.buf[i], o.idBuf[i], err)
		}
		o.bufSize = 0
		o.buf = o.buf[:0]
		o.idBuf = o.idBuf[:0]
		o.lastSendAt = time.Now()
	}()

	lg := &pb.LogGroup{Logs: o.buf}
	for {
		// 发送请求
		err = o.KLog.PutLogs(lg, o.options.ProjectName, o.options.LogPoolName)
		if err == nil {
			// 成功
			return
		}

		o.KLog.Config.Logger.Warnf("klog.AsyncClient.Send: sleep then retry, project=%s, pool=%s, err=%s", o.options.ProjectName, o.options.LogPoolName, err.Error())

		if IsError(err, UserNotExist) || IsError(err, ProjectOrLogPoolNotExist) {
			// 用户未开通kLog或日志池不存在
			if o.options.DropIfPoolNotExists {
				// 根据用户配置，丢弃但标记成功
				return
			}
		}

		retried += o.KLog.Config.MaxRetries
		if retried >= o.KLog.Config.MaxRetries+o.options.ExtraMaxRetries && retried >= 0 {
			break
		}

		// 其他问题都需要重试
		timer := service.MakeRandomTimer(retried)
		select {
		case <-timer.C:
			// API首次请求本身也算1次
			retried++
			continue
		case <-o.ctx.Done():
			// 收到停止信号
			o.KLog.Config.Logger.Infof("INFO AsyncClient.Send: cancel received, stop retry, project=%s, pool=%s", o.options.ProjectName, o.options.LogPoolName)
			return
		}
	}
	o.KLog.Config.Logger.Errorf("klog.AsyncClient.Send: max retries(%d times) reached, %d log drops, project=%s, pool=%s, err=%s", retried, len(lg.Logs), o.options.ProjectName, o.options.LogPoolName, err.Error())
}

func (o *AsyncClient) doCallback(log *pb.Log, seqNo uint64, err error) {
	if o.callback != nil {
		o.callback(log, seqNo, err)
	}
}

func CheckLog(log *pb.Log) error {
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
