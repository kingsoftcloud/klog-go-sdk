## How To Use

### 引用相关包

```go
    import (
    	"xxxxxx"
    	"xxxxxx"
    )

```

### 初始化客户端

```go
     credentials := credentials.NewStaticCredentials("<AccessKeyID>","<AccessKeySecret>","")
     client := klog.New(&service.Config{
     		Credentials: credentials.NewStaticCredentials(AK, SK, ""),
     		Endpoint:    "klog-cn-beijing-internal.ksyun.com",
     		Region:      "cn-beijing-6",
     		AccountId:   "",
     		DisableSSL:  true,
     		LogHTTPBody: true,
     		LogLevel:    1,
     		Logger:      os.Stdout,
     		MaxRetries:  3,
     	})

```

### 推送数据

```go
    err := client.PutLogs("<InputData>", "<ProjectName>", "<TargetLogPool>")

```