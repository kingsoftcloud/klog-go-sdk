package klog

import (
	"gitee.com/klogsdk/klog-go-sdk/internal/apierr"
	"math"
	"math/rand"
	"reflect"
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

func convertStruct2Map(s interface{}, tagName string) map[string]interface{} {
	res := map[string]interface{}{}
	v := reflect.ValueOf(s)

	// 指针类型取值
	if v.Kind() == reflect.Ptr {
		v = v.Elem()
	}

	// 非struct类型不能转换
	if v.Kind() != reflect.Struct {
		return nil
	}

	t := v.Type()
	for i := 0; i < v.NumField(); i++ {
		fi := t.Field(i)

		if fi.Anonymous && fi.IsExported() {
			m := convertStruct2Map(v.Field(i).Interface(), tagName)

			// 可能会覆盖前面的值，由遍历 field 的顺序决定
			for k, vv := range m {
				res[k] = vv
			}
		} else if fi.IsExported() {
			if tagValue := fi.Tag.Get(tagName); tagValue != "" {
				res[tagValue] = v.Field(i).Interface()
			}
		}
	}
	return res
}

func convertStruct2MapDefault(s interface{}) map[string]interface{} {
	return convertStruct2Map(s, "json")
}
