package backoff

import (
	"math"
	"time"
)

// Logarithmic grows interval by formula `value*log(attempt+1)`
// where `n` - number of attempts.
// Example (for 10 second interval):
// * 1st step - 7 second
// * 2nd step - 11 second
// * 3rd step - 14 second
// * ...
type Logarithmic struct {
	base
	// MaxDelay caps the calculated delay. Zero means defaultMaxDelay (24 hours).
	MaxDelay time.Duration
}

func (b Logarithmic) Next(interval time.Duration, attempt int) time.Duration {
	maxDelay, ok := b.eval(interval, b.MaxDelay, attempt)
	if !ok {
		return 0
	}
	mult := math.Log(float64(attempt) + 1)
	if mult >= float64(maxDelay)/float64(interval) {
		return maxDelay
	}
	return time.Duration(float64(interval) * mult)
}
