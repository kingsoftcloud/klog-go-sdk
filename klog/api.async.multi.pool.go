package klog

import (
	"fmt"
	pb "ksyun.com/cbd/klog-sdk/protobuf"
	"ksyun.com/cbd/klog-sdk/service"
)

type AsyncMultiPoolClient struct {
	AsyncClients map[string]*AsyncClient
	KLogConfig   *service.Config
	Options      *AsyncMultiPoolClientOptions
}

type AsyncMultiPoolClientOptions struct {
	Callback            func(*pb.Log, uint64, error)
	DropIfPoolNotExists bool
	QueueSize           int
}

func NewAsyncMultiPoolClient(options *AsyncMultiPoolClientOptions, kLogConfig *service.Config) *AsyncMultiPoolClient {
	return &AsyncMultiPoolClient{
		AsyncClients: make(map[string]*AsyncClient, 0),
		KLogConfig:   kLogConfig,
		Options:      options,
	}
}

func (o *AsyncMultiPoolClient) PushLog(projectName, logPoolName string, log *pb.Log) uint64 {
	var client *AsyncClient
	var ok bool
	key := fmt.Sprintf("%s\001%s", projectName, logPoolName)

	if client, ok = o.AsyncClients[key]; !ok {
		client = NewAsyncClient(&AsyncClientOptions{
			ProjectName:         projectName,
			LogPoolName:         logPoolName,
			Callback:            o.Options.Callback,
			DropIfPoolNotExists: o.Options.DropIfPoolNotExists,
			QueueSize:           o.Options.QueueSize,
		}, o.KLogConfig)
		o.AsyncClients[key] = client
	}
	return client.PushLog(log)
}

func (o *AsyncMultiPoolClient) Stop() {
	for _, client := range o.AsyncClients {
		client.Stop(false)
	}
	for _, client := range o.AsyncClients {
		client.wg.Wait()
	}
}
