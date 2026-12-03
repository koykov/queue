package backoff

import (
	"testing"
	"time"
)

func TestPolynomial(t *testing.T) {
	const (
		interval = time.Second
		day      = 24 * time.Hour
	)

	cases := []struct {
		name     string
		interval time.Duration
		attempt  int
		k        uint64
		max      time.Duration
		want     time.Duration
	}{
		{
			name:     "linear exponent",
			interval: interval,
			attempt:  4,
			k:        1,
			want:     4 * interval,
		},
		{
			name:     "quadratic exponent",
			interval: interval,
			attempt:  3,
			k:        2,
			want:     9 * interval,
		},
		{
			name:     "cubic exponent",
			interval: interval,
			attempt:  3,
			k:        3,
			want:     27 * interval,
		},
		{
			name:     "zero attempt",
			interval: interval,
			attempt:  0,
			k:        3,
			want:     0,
		},
		{
			// math.Pow(0, 0) == 1, so a zero exponent always returns the interval.
			name:     "zero exponent zero attempt",
			interval: interval,
			attempt:  0,
			k:        0,
			want:     interval,
		},
		{
			name:     "zero exponent tenth attempt",
			interval: interval,
			attempt:  10,
			k:        0,
			want:     interval,
		},
		{
			name:     "custom interval",
			interval: 100 * time.Millisecond,
			attempt:  2,
			k:        3,
			want:     800 * time.Millisecond,
		},
		{
			name:     "last attempt under default limit",
			interval: interval,
			attempt:  44,
			k:        3,
			want:     85184 * interval,
		},
		{
			name:     "over default limit",
			interval: interval,
			attempt:  45,
			k:        3,
			want:     day,
		},
		{
			name:     "custom limit not reached",
			interval: interval,
			attempt:  3,
			k:        3,
			max:      time.Minute,
			want:     27 * interval,
		},
		{
			name:     "custom limit",
			interval: interval,
			attempt:  10,
			k:        3,
			max:      time.Minute,
			want:     time.Minute,
		},
		{
			name:     "zero interval",
			interval: 0,
			attempt:  5,
			k:        3,
			want:     0,
		},
		{
			name:     "negative attempt",
			interval: interval,
			attempt:  -1,
			k:        3,
			want:     0,
		},
	}

	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			b := Polynomial{K: c.k, MaxDelay: c.max}
			if got := b.Next(c.interval, c.attempt); got != c.want {
				t.Fatalf("Polynomial{K: %d}.Next(%v, %d) = %v, want %v", c.k, c.interval, c.attempt, got, c.want)
			}
		})
	}
}
