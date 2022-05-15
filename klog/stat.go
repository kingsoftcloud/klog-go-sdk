package klog

import (
	"sync"
	"sync/atomic"
)

type Stat struct {
	SentBatches     int64
	FailedBatches   int64
	CanceledLogs    int64
	CurRetried      int64
	DroppedLogs     int64
	FailedLogs      int64
	LastError       string
	LastLogs        int64
	LastRetried     int64
	LastRetriedAt   string
	LastSucceededAt string
	Retried         int64
	SentLogs        int64
	StartedAt       string

	lock     *sync.Mutex
	lastStat *Stat
}

func newStat() *Stat {
	return &Stat{
		lock:     new(sync.Mutex),
		lastStat: new(Stat),
	}
}

func (o *Stat) addSentBatches(n int)        { atomic.AddInt64(&o.SentBatches, int64(n)) }
func (o *Stat) addFailedBatches(n int)      { atomic.AddInt64(&o.FailedBatches, int64(n)) }
func (o *Stat) addCanceledLogs(n int)       { atomic.AddInt64(&o.CanceledLogs, int64(n)) }
func (o *Stat) setCurRetried(n int)         { atomic.StoreInt64(&o.CurRetried, int64(n)) }
func (o *Stat) addDroppedLogs(n int)        { atomic.AddInt64(&o.DroppedLogs, int64(n)) }
func (o *Stat) addFailedLogs(n int)         { atomic.AddInt64(&o.FailedLogs, int64(n)) }
func (o *Stat) addLastLogs(n int)           { atomic.AddInt64(&o.LastLogs, int64(n)) }
func (o *Stat) setLastRetried(n int)        { atomic.StoreInt64(&o.LastRetried, int64(n)) }
func (o *Stat) addRetried(n int)            { atomic.AddInt64(&o.Retried, int64(n)) }
func (o *Stat) addSentLogs(n int)           { atomic.AddInt64(&o.SentLogs, int64(n)) }
func (o *Stat) setLastError(e string)       { o.LastError = e }
func (o *Stat) setLastRetriedAt(e string)   { o.LastRetriedAt = e }
func (o *Stat) setLastSucceededAt(e string) { o.LastSucceededAt = e }
func (o *Stat) setStartedAt(e string)       { o.StartedAt = e }

func (o *Stat) getCurrent() *Stat {
	return &Stat{
		SentBatches:   atomic.LoadInt64(&o.SentBatches),
		FailedBatches: atomic.LoadInt64(&o.FailedBatches),
		CanceledLogs:  atomic.LoadInt64(&o.CanceledLogs),
		CurRetried:    atomic.LoadInt64(&o.CurRetried),
		DroppedLogs:   atomic.LoadInt64(&o.DroppedLogs),
		FailedLogs:    atomic.LoadInt64(&o.FailedLogs),
		LastLogs:      atomic.LoadInt64(&o.LastLogs),
		LastRetried:   atomic.LoadInt64(&o.LastRetried),
		Retried:       atomic.LoadInt64(&o.Retried),
		SentLogs:      atomic.LoadInt64(&o.SentLogs),
	}
}

func (o *Stat) getDelta() *Stat {
	o.lock.Lock()
	defer o.lock.Unlock()
	cur := o.getCurrent()
	d := &Stat{
		SentBatches:     cur.SentBatches - o.lastStat.SentBatches,
		FailedBatches:   cur.FailedBatches - o.lastStat.FailedBatches,
		CanceledLogs:    cur.CanceledLogs - o.lastStat.CanceledLogs,
		CurRetried:      cur.CurRetried - o.lastStat.CurRetried,
		DroppedLogs:     cur.DroppedLogs - o.lastStat.DroppedLogs,
		FailedLogs:      cur.FailedLogs - o.lastStat.FailedLogs,
		LastLogs:        cur.LastLogs - o.lastStat.LastLogs,
		LastRetried:     cur.LastRetried - o.lastStat.LastRetried,
		Retried:         cur.Retried - o.lastStat.Retried,
		SentLogs:        cur.SentLogs - o.lastStat.SentLogs,
		LastError:       o.LastError,
		LastRetriedAt:   o.LastRetriedAt,
		LastSucceededAt: o.LastSucceededAt,
		StartedAt:       o.StartedAt,
	}
	o.lastStat = cur
	return d
}
