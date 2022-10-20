package main

import (
	"encoding/json"
	"gitee.com/klogsdk/klog-go-sdk/credentials"
	"gitee.com/klogsdk/klog-go-sdk/klog"
	"log"
	"net/http"
)

func main() {
	var ak = "AKLThvkToVyFR5y7CmcELNiKsA"
	var sk = "OC1Zn9Vf0eInm7/tQ1NqZslSFnsSFPkQeKDvIsuvY7s+eO9+ySrYySV5mtOE76ZqxQ=="
	// var st = "sessionToken can be null if you don't use role accesskey"
	var st = ""
	c := klog.NewClient(&klog.ClientOptions{
		Credentials: credentials.NewStaticCredentials(ak, sk, st),
		Endpoint:    "http://klog.api.ksyun.com",
		LogLevel:    klog.LevelDebug,
		HTTPClient:  http.DefaultClient,
	})
	var s = `{"Page": 0, "Size": 100, "ProjectName": "klog-service"}`
	listProjReq := new(klog.ListLogPoolReq)
	if err := json.Unmarshal([]byte(s), listProjReq); err != nil {
		log.Println(err)
	}
	projResp, err := c.ListLogPools(listProjReq)
	if err != nil {
		log.Println(err)
		return
	}
	bs, _ := json.Marshal(projResp)
	log.Println(string(bs))
}
