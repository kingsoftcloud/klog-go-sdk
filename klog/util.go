package klog

import (
	"gitee.com/klogsdk/klog-go-sdk/internal/apierr"
	"math"
	"math/rand"
	"time"
)

var BeijingZone = time.FixedZone("beijing", 3600*8)
var timeFormat = "2006-01-02T15:04:05.000+0800"

func makeRandomTimer(count int) *time.Timer {
	var mSec float64
	if count <= 0 {
		count = 1
	}
	if count < 10 {
		mSec = math.Pow(2, float64(count)) * 200
	}

	mSec += rand.Float64() * mSec

	if mSec == 0 || mSec > 90000 {
		mSec = 90000
	}
	return time.NewTimer(time.Duration(mSec) * time.Millisecond)
}

func IsError(err error, code string) bool {
	if e, ok := err.(*apierr.BaseError); ok {
		return e.Code() == code
	}
	return false
}

func nowString() string {
	return time.Now().In(BeijingZone).Format(timeFormat)
}

func sliceContains(ss []string, x string) bool {
	for _, s := range ss {
		if x == s {
			return true
		}
	}
	return false
}
