package backoff

import "time"

// Linear multiplies interval to attempts value.
// Example (for 1 second interval):
// * 1st step - 1 second
// * 2nd step - 2 second
// * 3rd step - 3 second
// * ...
type Linear struct {
	base
	// MaxDelay caps the calculated delay. Zero means defaultMaxDelay (24 hours).
	MaxDelay time.Duration
}

func (b Linear) Next(interval time.Duration, attempt int) time.Duration {
	maxDelay, ok := b.eval(interval, b.MaxDelay, attempt)
	if !ok {
		return 0
	}
	if int64(attempt) > int64(maxDelay/interval) {
		return maxDelay
	}
	return interval * time.Duration(attempt)
}
