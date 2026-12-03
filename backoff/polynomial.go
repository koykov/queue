package backoff

import (
	"math"
	"time"
)

// Polynomial grows interval by formula `value*attempt^k`
// where `n` - number of attempts and `k` - constant.
// Example (for 1 second interval and k=3):
// * 1st step - 1 second
// * 2nd step - 8 second
// * 3rd step - 27 second
// * ...
type Polynomial struct {
	base
	// Power of the polynomial.
	K uint64
	// MaxDelay caps the calculated delay. Zero means defaultMaxDelay (24 hours).
	MaxDelay time.Duration
}

func (b Polynomial) Next(interval time.Duration, attempt int) time.Duration {
	maxDelay, ok := b.eval(interval, b.MaxDelay, attempt)
	if !ok {
		return 0
	}
	mult := math.Pow(float64(attempt), float64(b.K))
	if mult >= float64(maxDelay)/float64(interval) {
		return maxDelay
	}
	return time.Duration(float64(interval) * mult)
}
