package main

import (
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

	userResp, err := c.GetUserStatus()
	if err != nil {
		log.Fatal(err)
	}
	if userResp.HasError() {
		log.Println(userResp.ErrorCode)
	} else {
		log.Printf("%+v", userResp)
	}

	// listProjResp, err := c.ListProjects(klog.NewListProjectReq(0, 10))
	// if err != nil {
	// 	log.Fatal(err)
	// }
	// reqId := listProjResp.GetRequestId()
	// log.Println(reqId)
	// if listProjResp.HasError() {
	// 	log.Println(listProjResp.ErrorCode)
	//
	// } else {
	// 	for _, project := range listProjResp.Projects {
	// 		log.Println(project.ProjectName)
	// 	}
	// }
}
