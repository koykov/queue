package backoff

import "time"

// Quadratic grows interval by formula `value*n^2`
// where `n` - number of attempts.
// Example (for 1 second interval):
// * 1st step - 1 second
// * 2nd step - 4 second
// * 3rd step - 9 second
// * ...
type Quadratic struct {
	base
	// MaxDelay caps the calculated delay. Zero means defaultMaxDelay (24 hours).
	MaxDelay time.Duration
}

func (b Quadratic) Next(interval time.Duration, attempt int) time.Duration {
	maxDelay, ok := b.eval(interval, b.MaxDelay, attempt)
	if !ok || attempt == 0 {
		return 0
	}
	mx, a := int64(maxDelay/interval), int64(attempt)
	if a > mx/a {
		return maxDelay
	}
	return interval * time.Duration(a*a)
}
