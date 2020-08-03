package klog

import (
	v2 "klog-sdk/internal/signer"
	pb "klog-sdk/protobuf"
	"klog-sdk/service"
	"sync"
)

var oprw sync.Mutex

type Klog struct {
	*service.Service
}

// Used for custom service initialization logic
var initService func(*service.Service)

// Used for custom request initialization logic
var initRequest func(*service.Request)

func New(config *service.Config) *Klog {
	service := &service.Service{
		Config:      service.DefaultConfig.Merge(config),
		ServiceName: "klog",
		APIVersion:  "0.1.0",
	}

	service.Initialize()

	service.Handlers.Sign.PushBack(v2.Sign)
	//TODO render it
	service.Handlers.Build.PushBack(nil)

	return &Klog{service}
}

// newRequest creates a new request for a S3 operation and runs any
// custom request initialization.
func (k *Klog) newRequest(op *service.Operation, params, data interface{}) *service.Request {
	req := service.NewRequest(k.Service, op, params, data)

	// Run custom request initialization if present
	if initRequest != nil {
		initRequest(req)
	}

	return req
}

var opPutLogs *service.Operation
//生成请求内容
func (k *Klog) PutLogsRequest(input *pb.LogGroup) (req *service.Request, output []byte) {
	oprw.Lock()
	defer oprw.Unlock()

	if opPutLogs == nil {
		opPutLogs = &service.Operation{
			Name:       "PutLogs",
			HTTPMethod: "POST",
			HTTPPath:   "/",
		}
	}

	if input == nil {
		input = &pb.LogGroup{}
	}

	req = k.newRequest(opPutLogs, input, output)
	req.Data = output
	return
}


func (k *Klog) PutLogs(input *pb.LogGroup) ([]byte, error) {
	req, out := k.PutLogsRequest(input)
	err := req.Send()
	return out, err
}