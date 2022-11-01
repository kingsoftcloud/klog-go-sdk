package main

import (
	"gitee.com/klogsdk/klog-go-sdk/credentials"
	"gitee.com/klogsdk/klog-go-sdk/klog"
	"net/http"
)

func main() {
	var ak = "AKLThvkToVyFR5y7CmcELNiKsA"
	var sk = "OC1Zn9Vf0eInm7/tQ1NqZslSFnsSFPkQeKDvIsuvY7s+eO9+ySrYySV5mtOE76ZqxQ=="
	// var st = "sessionToken can be null if you don't use role accesskey"
	var st = ""
	c := klog.NewClient(&klog.ClientOptions{
		Credentials: credentials.NewStaticCredentials(ak, sk, st),
		Endpoint:    "http://10.69.68.36:8081",
		LogLevel:    klog.LevelDebug,
		HTTPClient:  http.DefaultClient,
	})
	c.CreateProject(&klog.ProjectInfo{ProjectName: ""})

	// var s = `{"Page": 0, "Size": 100}`
	// listLogPoolReq := new(klog.ListLogPoolReq)
	// if err := json.Unmarshal([]byte(s), listLogPoolReq); err != nil {
	// 	log.Println(err)
	// }
	// listLogPoolReq.ProjectName = "klog-service"
	// listLogPoolReq.LogPoolName = "hedwig"
	// listPoolResp, err := c.ListLogPools(listLogPoolReq)
	// if err != nil {
	// 	log.Println(err)
	// 	return
	// }
	// bs, _ := json.Marshal(listPoolResp)
	// log.Println(string(bs))
	// reqId := listPoolResp.GetRequestId()
	// log.Println(reqId)
}
