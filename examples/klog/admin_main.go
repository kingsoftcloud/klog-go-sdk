package main

import (
	"gitee.com/klogsdk/klog-go-sdk/credentials"
	"gitee.com/klogsdk/klog-go-sdk/klog"
	"log"
	"net/http"
)

func main() {
	var ak = "yourAccessKeyId"
	var sk = "yourSecretKey"
	var st = "sessionToken can be null if you don't use role accesskey"
	c := klog.NewClient(&klog.ClientOptions{
		Credentials: credentials.NewStaticCredentials(ak, sk, st),
		Endpoint:    "http://127.0.0.1:9999",
		LogLevel:    klog.LevelDebug,
		HTTPClient:  http.DefaultClient,
	})
	listProjResp, err := c.ListProjects(klog.NewListProjectReq(0, 10))
	if err != nil {
		log.Fatal(err)
	}
	if listProjResp.HasError() {
		log.Println(listProjResp.ErrorCode)

	} else {
		for _, project := range listProjResp.Projects {
			log.Println(project.ProjectName)
		}
	}
}
