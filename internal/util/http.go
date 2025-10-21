package util

import "time"

func NewTickerRateLimiter(rps int) <-chan time.Time {
	if rps <= 0 {
		rps = 1
	}
	t := time.NewTicker(time.Second / time.Duration(rps))
	return t.C
}
