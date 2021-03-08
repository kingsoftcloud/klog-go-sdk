package sequence

import "sync/atomic"

type generator struct {
	number uint64
}

var g *generator

func GetSeqNo() uint64 {
	return atomic.AddUint64(&g.number, 1)
}

func init() {
	g = new(generator)
}
