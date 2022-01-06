package klog

import (
	"fmt"
	"gitee.com/klogsdk/klog-go-sdk/credentials"
	v2 "gitee.com/klogsdk/klog-go-sdk/internal/signer"
	pb "gitee.com/klogsdk/klog-go-sdk/protobuf"
	"gitee.com/klogsdk/klog-go-sdk/service"
	"net/http"
	"sync"
)

type ClientOptions struct {
	AccessKey   string
	SecretKey   string
	Credentials *credentials.Credentials
	Endpoint    string
	HTTPClient  *http.Client
	Logger      service.Logger
	LogLevel    int

	// Callback: 每条日志在发送成功或丢弃时调用。
	// log: 日志数据
	// seqNo: 日志顺序号
	// retried: 这条日志重试了几次
	// err: nil表示发送成功。非nil表示错误，并且该条日志被丢弃。
	Callback func(log *pb.Log, seqNo uint64, projectName string, logPoolName string, retried int, err error)

	DropIfPoolNotExists bool
	QueueSize           int
	DropWhenQueueIsFull bool
	RateLimit           int
	DownSampleRate      float64

	// 客户端的重试次数
	// 0: 5000次 (默认值)
	// -1: 0次
	MaxRetries int

	// 标识您上报的app名字
	AppName string
}

type Client struct {
	workers sync.Map
	options *ClientOptions
	service *service.Service
	lock    sync.Mutex
}

func NewClient(options *ClientOptions) *Client {
	s := &service.Service{
		Config: service.MakeConfig(&service.Config{
			AccessKey:               options.AccessKey,
			SecretKey:               options.SecretKey,
			Credentials:             options.Credentials,
			Endpoint:                options.Endpoint,
			AppName:                 options.AppName,
			Logger:                  options.Logger,
			LogLevel:                options.LogLevel,
			MaxRetries:              0,
			DisableComputeChecksums: true,
			CompressMethod:          service.CompressMethodLz4,
		}),
	}
	s.Initialize()
	s.Handlers.Sign.PushBack(v2.Sign)

	return &Client{
		workers: sync.Map{},
		service: s,
		options: options,
		lock:    sync.Mutex{},
	}
}

// Push 异步发送一条log，返回这条log的seq number
// seq number用来在callback中跟踪发送情况。
// seq number只在进程内有效。
// 如果返回0，表示日志被抛弃
func (o *Client) Push(projectName, logPoolName string, log *pb.Log) uint64 {
	var w *worker
	key := fmt.Sprintf("%s__%s", projectName, logPoolName)

	if itf, ok := o.workers.Load(key); !ok {
		w = o.createOrLoadWorker(projectName, logPoolName)
	} else {
		w, _ = itf.(*worker)
	}
	return w.push(log)
}

// PushString 是 Push 的一个便利用法。
func (o *Client) PushString(projectName, logPoolName, message string, timestamp int64) uint64 {
	log := &pb.Log{
		Time: timestamp,
		Contents: []*pb.Log_Content{
			{Key: "message", Value: message},
		},
	}
	return o.Push(projectName, logPoolName, log)
}

// Stop 用于程序退出
func (o *Client) Stop() {
	o.workers.Range(func(_, itf interface{}) bool {
		w, _ := itf.(*worker)
		w.stop()
		return true
	})
}

// Flush 在程序结束的时候，需要调用一次该函数
func (o *Client) Flush() {
	o.workers.Range(func(_, itf interface{}) bool {
		w, _ := itf.(*worker)
		w.flush()
		return true
	})
}

func (o *Client) createOrLoadWorker(projectName, logPoolName string) *worker {
	o.lock.Lock()
	defer o.lock.Unlock()
	var w *worker
	key := fmt.Sprintf("%s__%s", projectName, logPoolName)
	if itf, ok := o.workers.Load(key); !ok {
		w = newWorker(o.options, o.service, projectName, logPoolName)
		o.workers.Store(key, w)
	} else {
		w, _ = itf.(*worker)
	}
	return w
}

func (o *Client) GetStats() map[string]*Stat {
	result := make(map[string]*Stat, 0)
	o.workers.Range(func(key interface{}, itf interface{}) bool {
		result[key.(string)] = itf.(*worker).getStat()
		return true
	})
	return result
}
