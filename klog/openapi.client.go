package klog

import (
	"bytes"
	"encoding/json"
	"fmt"
	"gitee.com/klogsdk/klog-go-sdk/credentials"
	"io/ioutil"
	"net/http"
	"strings"
	"time"
)

type adminClient struct {
	opts *ClientOptions
	stat *Stat
}

func newAdminClient(opts *ClientOptions, stat *Stat) *adminClient {
	o := &adminClient{opts: opts, stat: stat}
	return o
}

func (o *adminClient) GetLogs(logInfoReq *LogInfoReq) (*LogInfoResp, error) {
	var api = "/GetLogs"
	if logInfoReq == nil {
		return nil, fmt.Errorf("adminClient.GetLogs request args can't be nil")
	}
	bsP, err := o.do(api, http.MethodPost, logInfoReq)
	if err != nil {
		return nil, err
	}
	var res = new(LogInfoResp)
	if err = json.Unmarshal(*bsP, res); err != nil {
		return nil, err
	}
	return res, nil
}

func (o *adminClient) ListProjects(listProjReq *ListProjectReq) (*ListProjectResp, error) {
	var api = "/ListProjects"
	bsP, err := o.do(api, http.MethodPost, listProjReq)
	if err != nil {
		return nil, err
	}
	var res = new(ListProjectResp)
	if err = json.Unmarshal(*bsP, res); err != nil {
		return nil, err
	}
	return res, nil
}

func (o *adminClient) ListLogPools(listLogPoolReq *ListLogPoolReq) (*ListLogPoolResp, error) {
	var api = "/ListLogPools"
	bsP, err := o.do(api, http.MethodPost, listLogPoolReq)
	if err != nil {
		return nil, err
	}
	var res = new(ListLogPoolResp)
	if err = json.Unmarshal(*bsP, res); err != nil {
		return nil, err
	}
	return res, nil
}

func (o *adminClient) do(api, method string, body interface{}) (*[]byte, error) {
	req, err := o.newPostReq(api, body)
	if err != nil {
		return nil, err
	}
	bsP, err := o.retryDoReq(req)
	if err != nil {
		return nil, err
	}
	return bsP, err
}

func (o *adminClient) newPostReq(api string, body interface{}) (*http.Request, error) {
	return o.newReq(http.MethodPost, api, body)
}

func (o *adminClient) newReq(method, api string, body interface{}) (*http.Request, error) {
	b, err := json.Marshal(body)
	if err != nil {
		return nil, err
	}

	var reader *bytes.Reader
	if body != nil {
		reader = bytes.NewReader(b)
	}

	req, err := http.NewRequest(strings.ToUpper(method), o.opts.Endpoint+api, reader)
	if err != nil {
		return nil, err
	}

	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("X-KSC-REQUEST-ID", newUUID().String())

	if err = signatureV4(o.cred(), "inner", req, reader); err != nil {
		return nil, err
	}
	return req, nil
}

func (o *adminClient) doReq(req *http.Request) (*[]byte, error) {
	requestId := req.Header.Get("X-KSC-REQUEST-ID")
	o.logger().Debugf("adminClient.doReq do api:[%s] requestId:[%s]", req.URL.RequestURI(), requestId)
	resp, err := o.opts.HTTPClient.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()
	bs, err := ioutil.ReadAll(resp.Body)
	if err != nil {
		return nil, err
	}
	return &bs, nil
}

func (o *adminClient) retryDoReq(req *http.Request) (*[]byte, error) {
	var res *[]byte
	var err error
	var retryTimes = 0
	for true {
		if retryTimes > o.opts.MaxRetries {
			break
		}
		res, err = o.doReq(req)
		if err == nil {
			break
		}
		retryTimes++
		o.stat.addRetried(1)
		o.stat.setLastRetried(retryTimes)
		time.Sleep(time.Duration(retryTimes*100) * time.Millisecond)
	}
	return res, err
}

func (o *adminClient) logger() Logger {
	return o.opts.Logger
}

func (o *adminClient) cred() *credentials.Credentials {
	return o.opts.Credentials
}
