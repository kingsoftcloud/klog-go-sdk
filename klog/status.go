package klog

type Status struct {
	StartedAt       string
	LastSucceededAt string
	LastRetriedAt   string
	CurRetried      int64
	LastRetried     int64
	LastSize        int64
	LastLogs        int64
	CurError        string
	LastError       string
	LastErrorAt     string
	CurQueueLen     int64
	TotalRetried    int64
	TotalSize       int64
	TotalBatches    int64
	TotalLogs       int64
}
