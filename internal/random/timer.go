package random

import (
	"math"
	"time"
)

func MakeRandomTimer(count int) *time.Timer {
	var sleepSec float64
	if count < 32 {
		sleepSec = math.Pow(2, float64(MakeRandomInt(count)))
		if sleepSec > 120 {
			sleepSec = 120
		}
	} else {
		sleepSec = 120
	}
	timer := time.NewTimer(time.Duration(sleepSec) * time.Second)
	return timer
}
