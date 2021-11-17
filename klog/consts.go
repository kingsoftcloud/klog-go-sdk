package klog

const (
	ApiVersion         = "0.3"
	MaxKeyCount        = 1000    // amount
	MaxKeySize         = 1 << 20 // byte
	MaxValueSize       = 1 << 20 // byte
	MaxBulkSize        = 4 << 10 // amount
	MaxLogSize         = 3000000 // byte
	MaxLogGroupSize    = 3000000 // byte
	LogGroupSizeToSend = 2000000 // byte
)
