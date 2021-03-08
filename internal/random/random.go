package random

import (
	"crypto/rand"
	"math/big"
)

func MakeRandomInt(max int) int {
	if i, err := rand.Int(rand.Reader, big.NewInt(int64(max))); err != nil {
		return 1
	} else {
		return int(i.Int64())
	}
}
