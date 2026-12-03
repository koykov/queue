package backoff

import "time"

// Exponential grows interval by formula `value*2^n`
// where `n` - number of attempts.
// Example (for 1 second interval):
// * 1st step - 1 second
// * 2nd step - 2 second
// * 3rd step - 4 second
// * 4th step - 8 second
// * ...
type Exponential struct {
	base
	// MaxDelay caps the calculated delay. Zero means defaultMaxDelay (24 hours).
	MaxDelay time.Duration
}

func (b Exponential) Next(interval time.Duration, attempt int) time.Duration {
	maxDelay, ok := b.eval(interval, b.MaxDelay, attempt)
	if !ok {
		return 0
	}
	// 2^attempt must fit into maxDelay/interval, otherwise the multiplication overflows.
	if attempt >= 63 || int64(1)<<uint(attempt) > int64(maxDelay/interval) {
		return maxDelay
	}
	return interval * time.Duration(int64(1)<<uint(attempt))
}
