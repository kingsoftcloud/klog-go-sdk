package integ

import (
	"fmt"
	"gitee.com/klogsdk/klog-go-sdk/klog"
	"gitee.com/klogsdk/klog-go-sdk/service"
	"github.com/stretchr/testify/assert"
	"testing"
	"time"
)

var endpoint = "http://127.0.0.1:8765"

func init() {
	newMockServer()
}

func TestMain(m *testing.M) {
	server.start()
	m.Run()
	server.stop()
}

func Test_MockServer(t *testing.T) {
	server.clearStat()
	_, _ = server.doRequest("/PutLogs?ProjectName=test&LogPoolName=test")
	a := assert.New(t)
	stat := server.getPoolStat("test", "test")
	a.Equal(1, stat.Requests)
	a.Equal(1, stat.C400)
	server.clearStat()
}

func Test_Send(t *testing.T) {
	server.clearStat()
	a := assert.New(t)
	p := "p"
	l := "l"
	client := klog.NewClient(&klog.ClientOptions{AccessKey: "ak", SecretKey: "sk", Endpoint: endpoint})

	client.PushString(p, l, "message", time.Now().UnixMilli())
	time.Sleep(time.Duration(2050) * time.Millisecond)
	stat := server.getPoolStat(p, l)
	a.Equal(1, stat.Requests)
	a.Equal(1, stat.C200)
	a.Equal(0, stat.C400)
	a.Equal(0, stat.C500)
	a.Equal(1, stat.Logs)
	a.Equal(1, stat.Contents)

	client.PushString(p, l, "message", time.Now().UnixMilli())
	client.PushString(p, l, "message", time.Now().UnixMilli())
	client.Flush()
	stat = server.getPoolStat(p, l)
	a.Equal(2, stat.Requests)
	a.Equal(2, stat.C200)
	a.Equal(0, stat.C400)
	a.Equal(0, stat.C500)
	a.Equal(3, stat.Logs)
	a.Equal(3, stat.Contents)

}

func Test_BatchSend(t *testing.T) {
	server.clearStat()
	a := assert.New(t)
	p := "p"
	l := "l"
	n := 12000
	client := klog.NewClient(&klog.ClientOptions{AccessKey: "ak", SecretKey: "sk", Endpoint: endpoint})
	for i := 0; i < n; i++ {
		client.PushString(p, l, "message", time.Now().UnixMilli())
	}

	client.Flush()
	stat := server.getPoolStat(p, l)
	a.Equal(3, stat.Requests)
	a.Equal(3, stat.C200)
	a.Equal(0, stat.C400)
	a.Equal(0, stat.C500)
	a.Equal(n, stat.Logs)
	a.Equal(n, stat.Contents)
}

func Test_InternalServerErrorAndMaxRetries(t *testing.T) {
	server.clearStat()
	a := assert.New(t)
	p := "p"
	l := "l"
	client := klog.NewClient(&klog.ClientOptions{
		AccessKey:  "ak",
		SecretKey:  "sk",
		Endpoint:   endpoint,
		MaxRetries: 4,
	})
	client.PushString(p, l, "message", time.Now().UnixMilli())
	server.setModeInternalServerError()
	client.Flush()
	stat := server.getPoolStat(p, l)
	a.Equal(5, stat.Requests)
	a.Equal(5, stat.C500)

	// test client stat
	clientStat := client.GetStats()["p__l"]
	a.Equal(1, int(clientStat.Batches))
	a.Less(0, int(clientStat.FailedBytes))
	a.Equal(1, int(clientStat.FailedLogs))
}

func Test_InternalServerErrorAndRecover(t *testing.T) {
	server.clearStat()
	a := assert.New(t)
	p := "p"
	l := "l"
	n := 8000
	client := klog.NewClient(&klog.ClientOptions{AccessKey: "ak", SecretKey: "sk", Endpoint: endpoint, QueueSize: 4096})

	mode500 := false
	for i := 0; i < n; i++ {
		if i%100 == 0 {
			if mode500 {
				server.setModeInternalServerError()
			} else {
				server.setModeNormal()
			}
			mode500 = !mode500
		}

		client.PushString(p, l, "message", time.Now().UnixMilli())
		time.Sleep(time.Millisecond * time.Duration(1))
	}
	server.setModeNormal()
	client.Flush()
	serverStat := server.getPoolStat(p, l)
	a.Equal(n, serverStat.Logs)
	a.Equal(n, serverStat.Contents)

	// test client stat
	clientStat := client.GetStats()["p__l"]
	now := time.Now().In(service.BeijingZone).Format("2006-01-02T15:04:05.000+0800")
	a.Equal(serverStat.C200, int(clientStat.Batches))
	a.Equal(0, int(clientStat.CanceledBytes))
	a.Equal(0, int(clientStat.CanceledLogs))
	a.Equal("", clientStat.CurError)
	a.Equal(0, int(clientStat.CurQueueLen))
	a.Equal(0, int(clientStat.CurRetried))
	a.Equal(0, int(clientStat.DroppedLogs))
	a.Equal(serverStat.C500, int(clientStat.ErrorReq))
	a.Less(0.0, clientStat.ErrorReqSec)
	a.Equal(0, int(clientStat.FailedBytes))
	a.Equal(0, int(clientStat.FailedLogs))
	a.Less(0, int(clientStat.LastBytes))
	a.NotEqual("", clientStat.LastError)
	a.Less(0, int(clientStat.LastLogs))
	a.Less(0.0, clientStat.LastReqMilliSec)
	//a.Greater(0, int(clientStat.LastRetried))
	a.Greater(now, clientStat.LastRetriedAt)
	a.Greater(now, clientStat.LastSucceededAt)
	a.Equal(serverStat.C200+serverStat.C500, int(clientStat.Req))
	a.Less(0.0, clientStat.ReqSec)
	a.Equal(serverStat.C500, int(clientStat.Retried))
	a.Less(0, int(clientStat.SentBytes))
	a.Equal(serverStat.Logs, int(clientStat.SentLogs))
	a.Greater(now, clientStat.StartedAt)
}

func Test_PoolNotExists(t *testing.T) {
	server.clearStat()
	a := assert.New(t)
	p := "p"
	l := "l"
	n := 10000
	client := klog.NewClient(&klog.ClientOptions{
		AccessKey:           "ak",
		SecretKey:           "sk",
		Endpoint:            endpoint,
		DropIfPoolNotExists: true,
	})
	server.setModeProjectOrLogPoolNotExist()
	for i := 0; i < n; i++ {
		client.PushString(p, l, "message", time.Now().UnixMilli())
	}
	client.Flush()
	serverStat := server.getPoolStat(p, l)
	a.Equal(0, serverStat.C200)
	a.Equal(3, serverStat.C400)

	// test client stat
	clientStat := client.GetStats()["p__l"]
	a.Equal(n, int(clientStat.CanceledLogs))
	a.Less(0, int(clientStat.CanceledBytes))
	a.Equal(serverStat.C400, int(clientStat.ErrorReq))
}

func Test_DropWhenQueueIsFull(t *testing.T) {
	server.clearStat()
	a := assert.New(t)
	p := "p"
	l := "l"
	n := 10000
	client := klog.NewClient(&klog.ClientOptions{
		AccessKey:           "ak",
		SecretKey:           "sk",
		Endpoint:            endpoint,
		DropWhenQueueIsFull: true,
		QueueSize:           1000,
	})
	server.setModeInternalServerError()
	for i := 0; i < n; i++ {
		client.PushString(p, l, "message", time.Now().UnixMilli())
	}
	server.setModeNormal()
	client.Flush()
	serverStat := server.getPoolStat(p, l)
	a.Greater(n, serverStat.Logs)
	a.Less(0, serverStat.Logs)

	// test client stat
	clientStat := client.GetStats()["p__l"]
	a.Equal(n-serverStat.Logs, int(clientStat.DroppedLogs))
	a.Equal(serverStat.Logs, int(clientStat.SentLogs))
}

func Test_DownSample(t *testing.T) {
	server.clearStat()
	a := assert.New(t)
	p := "p"
	l := "l"
	n := 10000
	downSampleRate := 0.1
	client := klog.NewClient(&klog.ClientOptions{
		AccessKey:      "ak",
		SecretKey:      "sk",
		Endpoint:       endpoint,
		DownSampleRate: downSampleRate,
	})
	for i := 0; i < n; i++ {
		client.PushString(p, l, "message", time.Now().UnixMilli())
	}
	client.Flush()
	serverStat := server.getPoolStat(p, l)
	a.Equal(int(downSampleRate*float64(n)), serverStat.Logs)

	// test client stat
	clientStat := client.GetStats()["p__l"]
	a.Equal(n-serverStat.Logs, int(clientStat.DroppedLogs))
	a.Equal(serverStat.Logs, int(clientStat.SentLogs))
}

func Test_MultiPool(t *testing.T) {
	server.clearStat()
	a := assert.New(t)
	p := "p"
	l := "l"
	poolCount := 3 // 分散到多少个日志池
	logsPerPool := 12000
	client := klog.NewClient(&klog.ClientOptions{AccessKey: "ak", SecretKey: "sk", Endpoint: endpoint})
	for i := 0; i < logsPerPool; i++ {
		for j := 0; j < poolCount; j++ {
			client.PushString(
				fmt.Sprintf("%s%d", p, j),
				fmt.Sprintf("%s%d", l, j),
				"message",
				time.Now().UnixMilli())
		}
	}

	client.Flush()
	for i := 0; i < poolCount; i++ {
		project := fmt.Sprintf("%s%d", p, i)
		pool := fmt.Sprintf("%s%d", l, i)
		serverStat := server.getPoolStat(project, pool)
		a.Equal(3, serverStat.Requests)
		a.Equal(3, serverStat.C200)
		a.Equal(0, serverStat.C400)
		a.Equal(0, serverStat.C500)
		a.Equal(logsPerPool, serverStat.Logs)
		a.Equal(logsPerPool, serverStat.Contents)

		// test client stat
		clientStat := client.GetStats()[fmt.Sprintf("%s__%s", project, pool)]
		a.Equal(serverStat.Logs, int(clientStat.SentLogs))
	}
}
