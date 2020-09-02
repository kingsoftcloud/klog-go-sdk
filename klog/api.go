package klog

import (
	"fmt"
	"github.com/golang/protobuf/proto"
	v2 "ksyun.com/cbd/klog-sdk/internal/signer"
	pb "ksyun.com/cbd/klog-sdk/protobuf"
	"ksyun.com/cbd/klog-sdk/service"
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

	return &Klog{service}
}

// newRequest creates a new request for a S3 operation and runs any
// custom request initialization.
func (k *Klog) newRequest(op *service.Operation, inputs []byte) *service.Request {
	req := service.NewRequest(k.Service, op, inputs)

	// Run custom request initialization if present
	if initRequest != nil {
		initRequest(req)
	}

	return req
}

var opPutLogs *service.Operation

//生成请求内容
func (k *Klog) PutLogsRequest(input []byte, params string) (req *service.Request) {
	oprw.Lock()
	defer oprw.Unlock()

	if opPutLogs == nil {
		opPutLogs = &service.Operation{
			Name:       "PutLogs",
			HTTPMethod: "POST",
			HTTPPath:   fmt.Sprintf("/PutLogs?%s", params),
		}
	}

	if input == nil {
		input = []byte{}
	}

	req = k.newRequest(opPutLogs, input)

	req.Data = input
	return
}

func (k *Klog) PutLogs(input *pb.LogGroup, targetProject, targetLogpool string) error {
	params := fmt.Sprintf("ProjectName=%s&LogPoolName=%s", targetProject, targetLogpool)
	bb, err := proto.Marshal(input)
	if err != nil {
		return err
	}
	req := k.PutLogsRequest(bb, params)
	err = req.Send()
	return err
}
