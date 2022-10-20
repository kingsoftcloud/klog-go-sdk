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

type NameInfo struct {
	ProjectName string `json:"projectName,omitempty"`
	LogPoolName string `json:"LogPoolName,omitempty"`
}

type PageInfo struct {
	Page int
	Size int
}

func (p *PageInfo) validatePageSize() error {
	if p.Page < 0 || p.Size < 0 {
		return fmt.Errorf("page or size argument can't less than 0")
	}
	return nil
}

type TimeRangeInfo struct {
	From int64
	To   int64
}

type LogInfoReq struct {
	*NameInfo
	*TimeRangeInfo
	Query    string
	HitsOpen bool
	Interval int64
}

func NewLogInfoReq(projectName string, logPoolName string, from int64, to int64, query string) *LogInfoReq {
	return &LogInfoReq{
		NameInfo: &NameInfo{
			ProjectName: projectName,
			LogPoolName: logPoolName,
		},
		TimeRangeInfo: &TimeRangeInfo{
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
	*NameInfo
	Description string
	CreateTime  string
}

type TagInfo struct {
	TagId    int
	TagKey   string
	TagValue string
}

type ListProjectReq struct {
	*PageInfo
	*NameInfo
	*TagInfo
}

func NewListProjectReq(page, size int) *ListProjectReq {
	return &ListProjectReq{PageInfo: &PageInfo{Page: page, Size: size}}
}

type ListLogPoolReq struct {
	*PageInfo
	*NameInfo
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
	return ErrorResp{ErrorCode: o.Error.Code, ErrorMessage: o.Error.Message, requestId: o.RequestId}
}

func (o *openAPIErrorResp) hasError() bool {
	return o.Error.Code != "" || o.Error.Message != ""
}

type ErrorResp struct {
	ErrorCode    string `json:"ErrorCode,omitempty"`
	ErrorMessage string `json:"ErrorMessage,omitempty"`
	requestId    string
	statusCode   int
}

func (o *ErrorResp) GetErrorResp() ErrorResp {
	return *o
}

func (o *ErrorResp) SetErrorResp(resp ErrorResp) {
	*o = resp
}

func (o ErrorResp) GetRequestId() string {
	return o.requestId
}

func (o ErrorResp) GetStatusCode() int {
	return o.statusCode
}

func (o *ErrorResp) SetStatusCode(statusCode int) {
	o.statusCode = statusCode
}

func (o *ErrorResp) SetRequestId(requestId string) {
	o.requestId = requestId
}

func (o *ErrorResp) HasError() bool {
	return o.ErrorCode != "" || o.ErrorMessage != ""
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
	*NameInfo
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
