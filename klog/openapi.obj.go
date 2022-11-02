package klog

import (
	"gitee.com/klogsdk/klog-go-sdk/internal/apierr"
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
	ProjectName string `json:"ProjectName,omitempty"`
	LogPoolName string `json:"LogPoolName,omitempty"`
}

func (o *NameInfo) validate() error {
	if o.ProjectName == "" || o.LogPoolName == "" {
		return apierr.New(RequestOpenAPIBodyInvalid, "ProjectName or LogPoolName is null", nil)
	}
	return nil
}

type PageInfo struct {
	Page int
	Size int
}

func (p *PageInfo) validate() error {
	if p.Page < 0 || p.Size < 0 {
		return apierr.New(RequestOpenAPIBodyInvalid, "page or size argument can't less than 0", nil)
	}
	return nil
}

type TimeRangeInfo struct {
	From int64
	To   int64
}

func (o *TimeRangeInfo) validate() error {
	if o.From == 0 || o.To == 0 {
		return apierr.New(RequestOpenAPIBodyInvalid, "From or To is not set or is zero", nil)
	}
	if o.From > o.To {
		return apierr.New(RequestOpenAPIBodyInvalid, "From is greater than To", nil)
	}
	return nil
}

type LogInfoReq struct {
	NameInfo
	TimeRangeInfo
	Query        string
	HitsOpen     bool
	Interval     int64
	Offset       int
	Size         int
	SortBy       []map[string]bool
	Aggregations interface{}
}

func NewLogInfoReq(projectName string, logPoolName string, from int64, to int64, query string) *LogInfoReq {
	return &LogInfoReq{
		NameInfo: NameInfo{
			ProjectName: projectName,
			LogPoolName: logPoolName,
		},
		TimeRangeInfo: TimeRangeInfo{
			From: from,
			To:   to,
		}, Query: query,
	}
}

func (o *LogInfoReq) ValidateReq() error {
	if err := o.NameInfo.validate(); err != nil {
		return err
	}
	if err := o.TimeRangeInfo.validate(); err != nil {
		return err
	}
	return nil
}

type ProjectInfo struct {
	ProjectName    string
	IamProjectId   int64
	IamProjectName string
	Region         string
	CreateTime     string
	UpdateTime     string
	Description    string
	Tags           []*TagInfo
	LogPoolNum     int
	Status         string
}

type LogPoolInfo struct {
	NameInfo
	Tags          []*TagInfo
	Partitions    int
	RetentionDays int
	LogPoolId     string
	Description   string
	CreateTime    string
	UpdateTime    string
}

type TagInfo struct {
	Id    int
	Key   string
	Value string
}

type ListProjectReq struct {
	PageInfo
	NameInfo
	TagInfo
}

func (o *ListProjectReq) ValidateReq() error {
	return o.PageInfo.validate()
}

func NewListProjectReq(page, size int) *ListProjectReq {
	return &ListProjectReq{PageInfo: PageInfo{Page: page, Size: size}}
}

type ListLogPoolReq struct {
	PageInfo
	NameInfo
	TagInfo
}

type DescribeProjectReq struct {
	NameInfo
}

func (o *DescribeProjectReq) ValidateReq() error {
	if o.ProjectName == "" {
		return apierr.New(RequestOpenAPIBodyInvalid, "ProjectName is null", nil)
	}
	return nil
}

type DescribeLogPoolReq struct {
	NameInfo
}

func (o *DescribeLogPoolReq) ValidateReq() error {
	return o.NameInfo.validate()
}

func (o *ListLogPoolReq) ValidateReq() error {
	if err := o.PageInfo.validate(); err != nil {
		return err
	}
	if o.ProjectName == "" {
		return apierr.New(RequestOpenAPIBodyInvalid, "ProjectName is null", nil)
	}
	return nil
}

type LogPolicyReq struct {
	Id            int64
	Name          string
	ProjectName   string
	DashBoardId   string
	DashBoardName string
	Queries       []map[string]interface{}
	ChannelParam  map[string]interface{}
	Condition     string
	ScheduleType  int64
	FixInterval   string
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
	Total        int64
	Count        int64
	HasSql       bool
	Logs         []map[string]interface{}
	Keys         []string
	Histogram    []*LogHistogram
	KeyValues    map[string][]interface{}
	Aggregations map[string]interface{}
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
	NameInfo
	Total    int64
	Count    int64
	LogPools []*LogPoolInfo
}

type UserInfoResp struct {
	ErrorResp
	UserId     string
	UserStatus int
}

type DescribeProjectResp struct {
	ErrorResp
	ProjectInfo
}

type DescribeLogPoolResp struct {
	ErrorResp
	LogPoolInfo
}
