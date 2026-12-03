package backoff

import "time"

const defaultMaxDelay = 24 * time.Hour

type base struct{}

func (base) eval(interval, limit time.Duration, attempt int) (time.Duration, bool) {
	if interval <= 0 || attempt < 0 {
		return 0, false
	}
	if limit > 0 {
		return limit, true
	}
	return defaultMaxDelay, true
}
