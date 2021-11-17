package main

import (
	"gitee.com/klogsdk/klog-go-sdk/klog"
	pb "gitee.com/klogsdk/klog-go-sdk/protobuf"
	"gitee.com/klogsdk/klog-go-sdk/service"
	"time"
)

func main() {
	client := klog.NewClient(&klog.ClientOptions{
		AccessKey: "yourAccessKey",
		SecretKey: "yourSecretKey",
		Endpoint:  "http://klog-cn-beijing.ksyun.com",
		LogLevel:  service.LevelDebug,
	})
	projectName := "yourProjectName"
	logPoolName := "yourLogPoolName"
	client.PushString(projectName, logPoolName, "hahaha1", time.Now().UnixMilli())
	client.PushString(projectName, logPoolName, "hahaha2", time.Now().UnixMilli())
	client.PushString(projectName, logPoolName, "hahaha3", time.Now().UnixMilli())

	pbLog := &pb.Log{Time: time.Now().UnixMilli()}
	pbLog.Contents = append(pbLog.Contents, &pb.Log_Content{
		Key:   "key1",
		Value: "hahaha4",
	})
	pbLog.Contents = append(pbLog.Contents, &pb.Log_Content{
		Key:   "key2",
		Value: "hahaha5",
	})
	pbLog.Contents = append(pbLog.Contents, &pb.Log_Content{
		Key:   "key3",
		Value: "hahaha6",
	})
	client.Push(projectName, logPoolName, pbLog)
	time.Sleep(time.Duration(10) * time.Second)

	// 在程序结束的时候，需要调用一次client.Flush()
	// client.Flush()
}
