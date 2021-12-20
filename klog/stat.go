package klog

type Stat struct {
	Batches         int64
	CanceledBytes   int64
	CanceledLogs    int64
	CurError        string
	CurQueueLen     int64
	CurRetried      int64
	DroppedLogs     int64
	ErrorReq        int64
	ErrorReqSec     float64
	FailedBytes     int64
	FailedLogs      int64
	LastBytes       int64
	LastError       string
	LastLogs        int64
	LastReqMilliSec float64
	LastRetried     int64
	LastRetriedAt   string
	LastSucceededAt string
	Req             int64
	ReqSec          float64
	Retried         int64
	SentBytes       int64
	SentLogs        int64
	StartedAt       string
}
