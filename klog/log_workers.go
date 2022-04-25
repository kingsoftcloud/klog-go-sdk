package klog

import (
	"bytes"
	"crypto/hmac"
	"crypto/sha1"
	"encoding/base64"
	"encoding/json"
	"fmt"
	"gitee.com/klogsdk/klog-go-sdk/credentials"
	"gitee.com/klogsdk/klog-go-sdk/internal"
	"gitee.com/klogsdk/klog-go-sdk/internal/apierr"
	pb "gitee.com/klogsdk/klog-go-sdk/protobuf"
	"gitee.com/klogsdk/klog-go-sdk/service"
	"github.com/golang/protobuf/proto"
	"github.com/pierrec/lz4/v4"
	"io/ioutil"
	"net/http"
	"sort"
	"strconv"
	"strings"
	"sync"
	"time"
	"unicode/utf8"
)

const (
	timeFormat = "Mon, 02 Jan 2006 15:04:05 GMT"
)

type grouper struct {
	options *ClientOptions
	service *service.Service
	lock    sync.Mutex

	rateLimiter *internal.RateLimit
	downSampler *internal.DownSampler
	buf         []*pb.Log
	bufSize     int
	stat        *Stat
	ch          chan []*pb.Log
}

func newGrouper(options *ClientOptions, s *service.Service) *grouper {
	g := &grouper{
		service: s,
		options: options,
		lock:    sync.Mutex{},
		stat:    new(Stat),
		ch:      make(chan []*pb.Log),
	}

	if options.RateLimit > 0 {
		g.rateLimiter = internal.NewRateLimit(options.RateLimit, 10)
	}
	if options.DownSampleRate > 0 {
		g.downSampler = internal.NewDownSampler(options.DownSampleRate)
	}
	go g.process()
	return g
}

func (o *grouper) push(projectName, logPoolName string, log *pb.Log) error {
	if o.downSampler != nil && !o.downSampler.Ok() {
		// 被降采样，抛弃这条日志
		o.stat.DroppedLogs++
		o.logger().Debugf("klog.worker.push: down sampled, drop 1 log, project=%s, pool=%s", projectName, logPoolName)
		return nil
	}

	// 如果限速
	if o.rateLimiter != nil {
		o.rateLimiter.Wait()
	}

	size := proto.Size(log)
	// 检查这条日志
	if err := o.checkLog(log, size); err != nil {
		o.stat.CanceledBytes += int64(size)
		o.stat.CanceledLogs++
		return nil
	}

	o.lock.Lock()
	defer o.lock.Unlock()
	if size+o.bufSize > MaxLogGroupSize {
		// 这条log与buf中的log size之和，超过限制，需要先把buf中的发送出去
		o.pushQueue()
	}

	// 处理这条log
	o.buf = append(o.buf, log)
	//o.idBuf = append(o.idBuf, ev.seqNo)
	o.bufSize += size
	if o.bufSize >= LogGroupSizeToSend || len(o.buf) >= MaxBulkSize {
		o.pushQueue()
	}
	return nil
}

func (o *grouper) pushQueue() {
	o.ch <- o.buf
	o.buf = make([]*pb.Log, 0)
	o.bufSize = 0
	return
}

type responseMessage struct {
	ErrorCode    string `json:"ErrorCode"`
	ErrorMessage string `json:"ErrorMessage"`
}

func (o *grouper) process() error {
	for logs := range o.ch {
		data, err := proto.Marshal(&pb.LogGroup{Logs: logs})
		if err != nil {
			return err
		}

		// todo filebeat文档转换也并行处理
		// todo 并行处理
		data, _ = compressLz4(data)
		url := o.options.Endpoint + "/PutLogsMultiPools"
		req, _ := http.NewRequest("POST", url, bytes.NewReader(data))
		req.Header.Set("Content-Length", strconv.Itoa(len(data)))
		req.Header.Set("Content-Type", "application/x-protobuf")
		req.Header.Set("Date", time.Now().UTC().Format(timeFormat))
		req.Header.Set("x-klog-api-version", o.service.AppFullName)
		req.Header.Set("x-klog-signature-method", "hmac-sha1")
		req.Header.Set("x-klog-compress-type", "lz4")
		if err = signature(req, o.service.Config.Credentials); err != nil {
			return err
		}
		t1 := time.Now().UnixMicro()

		// todo 并行处理
		resp, err := o.service.Config.HTTPClient.Do(req)
		milliSec := float64(time.Now().UnixMicro()-t1) / 1000
		if err != nil {
			return err
		}
		if resp.StatusCode == 0 || resp.StatusCode >= 300 {
			defer resp.Body.Close()
			if responseBody, err := ioutil.ReadAll(resp.Body); err == nil {
				result := new(responseMessage)
				err = json.Unmarshal(responseBody, result)
				if err == nil {
					return apierr.New(result.ErrorCode, result.ErrorMessage, nil)
				}
			}
			msg := fmt.Sprintf("unknown error, code=%v", resp.StatusCode)
			return apierr.New("UnknownError", msg, nil)
		} else if resp.ContentLength > 0 {
			_, _ = ioutil.ReadAll(resp.Body)
			_ = resp.Body.Close()
		}

		o.stat.Req++
		o.stat.LastReqMilliSec = milliSec
		o.stat.ReqSec += milliSec / 1000
		if err != nil {
			o.stat.ErrorReq++
			o.stat.ErrorReqSec += o.stat.LastReqMilliSec / 1000
		}
	}
	return nil
}

func signature(req *http.Request, cred *credentials.Credentials) error {
	c, err := cred.Get()
	if err != nil {
		return err
	}
	h := hmac.New(sha1.New, []byte(c.SecretAccessKey))

	h.Write([]byte(req.Method))
	h.Write([]byte("\n"))

	if len(req.Header["Content-Md5"]) > 0 {
		h.Write([]byte(req.Header["Content-Md5"][0]))
	}
	h.Write([]byte("\n"))

	if len(req.Header["Content-Type"]) > 0 {
		h.Write([]byte(req.Header["Content-Type"][0]))
	}
	h.Write([]byte("\n"))

	if len(req.Header["Date"]) > 0 {
		h.Write([]byte(req.Header["Date"][0]))
	}
	h.Write([]byte("\n"))

	var kLogHeaderKeys []string
	for k := range req.Header {
		k = strings.ToLower(k)
		if strings.HasPrefix(k, "x-klog") {
			kLogHeaderKeys = append(kLogHeaderKeys, k)
		}
	}
	sort.Strings(kLogHeaderKeys)
	for i := range kLogHeaderKeys {
		h.Write([]byte(kLogHeaderKeys[i]))
		h.Write([]byte(":"))
		h.Write([]byte(req.Header.Get(kLogHeaderKeys[i])))
		h.Write([]byte("\n"))
	}

	h.Write([]byte(req.URL.RequestURI()))
	req.Header.Set("Authorization", "KLOG "+c.AccessKeyID+":"+base64.StdEncoding.EncodeToString(h.Sum(nil)))
	return nil
}

func compressLz4(data []byte) ([]byte, error) {
	buf := new(bytes.Buffer)
	z := lz4.NewWriter(buf)
	_ = z.Apply(lz4.BlockSizeOption(lz4.Block1Mb))
	_, err := z.Write(data)
	if err != nil {
		return nil, apierr.New("CompressLz4", "failed to write", err)
	}
	err = z.Close()
	if err != nil {
		return nil, apierr.New("CompressLz4", "failed to close", err)
	}
	return buf.Bytes(), nil
}

func (o *grouper) logger() service.Logger {
	return o.service.Config.Logger
}

func (o *grouper) checkLog(log *pb.Log, size int) error {
	if size > MaxLogSize {
		return apierr.New(MaxLogSizeExceeded, fmt.Sprintf("the size of this log[%d] should not be greater than is %d", size, MaxLogSize), nil)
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

type processor struct {
	in  chan []*pb.Log
	out chan []byte
}

func newProcessor(ch chan []*pb.Log) *processor {
	return &processor{}
}
