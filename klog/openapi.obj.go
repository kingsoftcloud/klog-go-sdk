package klog

import (
	"fmt"
)

type iRequestId interface {
	GetRequestId() string
	SetRequestId(string)
}

type iStatusCode interface {
	GetStatusCode() int
	SetStatusCode(int)
}

type IKLogError interface {
	SetErrorResp(ErrorResp)
	GetErrorResp() ErrorResp
}

type nameInfo struct {
	ProjectName string
	LogPoolName string
}

type pageInfo struct {
	Page int
	Size int
}

func (p *pageInfo) validatePageSize() error {
	if p.Page < 0 || p.Size < 0 {
		return fmt.Errorf("page or size argument can't less than 0")
	}
	return nil
}

type timeRangeInfo struct {
	From int64
	To   int64
}

type LogInfoReq struct {
	*nameInfo
	*timeRangeInfo
	Query    string
	HitsOpen bool
	Interval int64
}

func NewLogInfoReq(projectName string, logPoolName string, from int64, to int64, query string) *LogInfoReq {
	return &LogInfoReq{
		nameInfo: &nameInfo{
			ProjectName: projectName,
			LogPoolName: logPoolName,
		},
		timeRangeInfo: &timeRangeInfo{
			From: from,
			To:   to,
		}, Query: query,
	}
}

type ProjectInfo struct {
	ProjectName    string
	IamProjectId   int64
	IamProjectName string
	Region         string
	CreateTime     string
}

type LogPoolInfo struct {
	*nameInfo
}

type TagInfo struct {
	TagId    int
	TagKey   string
	TagValue string
}

type ListProjectReq struct {
	*pageInfo
	*nameInfo
	*TagInfo
}

func NewListProjectReq(page, size int) *ListProjectReq {
	return &ListProjectReq{pageInfo: &pageInfo{Page: page, Size: size}}
}

type ListLogPoolReq struct {
	*pageInfo
	*nameInfo
	*TagInfo
}

type openAPIErrorResp struct {
	RequestId string
	Error     struct {
		Code    string
		Message string
		Type    string
	}
}

func (o *openAPIErrorResp) convert2KlogResp() ErrorResp {
	return ErrorResp{ErrorCode: &o.Error.Code, ErrorMessage: &o.Error.Message, requestId: o.RequestId}
}

func (o *openAPIErrorResp) hasError() bool {
	return o.Error.Code != "" || o.Error.Message != ""
}

type ErrorResp struct {
	ErrorCode    *string `json:"ErrorCode,omitempty"`
	ErrorMessage *string `json:"ErrorMessage,omitempty"`
	requestId    string
	statusCode   int
}

func (o *ErrorResp) GetErrorResp() ErrorResp {
	return *o
}

func (o *ErrorResp) SetErrorResp(resp ErrorResp) {
	*o = resp
}

func (o *ErrorResp) GetRequestId() string {
	return o.requestId
}

func (o *ErrorResp) GetStatusCode() int {
	return o.statusCode
}

func (o *ErrorResp) SetStatusCode(statusCode int) {
	o.statusCode = statusCode
}

func (o *ErrorResp) SetRequestId(requestId string) {
	o.requestId = requestId
}

func (o *ErrorResp) HasError() bool {
	if o.ErrorCode == nil || o.ErrorMessage == nil {
		return false
	} else {
		return *o.ErrorCode != "" || *o.ErrorMessage != ""
	}
}

type LogInfoResp struct {
	ErrorResp
	Total     int64
	Count     int64
	HasSql    bool
	Logs      []map[string]interface{}
	Keys      []string
	Histogram []*LogHistogram
	KeyValues map[string][]interface{}
}

type LogHistogram struct {
	Key      string
	LogCount int64
}

type ListProjectResp struct {
	ErrorResp
	Total    int64
	Count    int64
	Projects []*ProjectInfo
}

type ListLogPoolResp struct {
	ErrorResp
	*nameInfo
	Total     int64
	Count     int64
	LogPools  []*LogPoolInfo
	requestId string
}

type UserInfoResp struct {
	ErrorResp
	UserId     string
	UserStatus int
}
