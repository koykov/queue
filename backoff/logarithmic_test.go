package backoff

import (
	"testing"
	"time"
)

func TestLogarithmic(t *testing.T) {
	const interval = time.Second

	cases := []struct {
		name     string
		interval time.Duration
		attempt  int
		want     time.Duration
	}{
		{
			// ln(1) == 0
			name:     "zero attempt",
			interval: interval,
			attempt:  0,
			want:     0,
		},
		{
			// ln(2) == 0.6931471805599453
			name:     "first attempt",
			interval: interval,
			attempt:  1,
			want:     693147180 * time.Nanosecond,
		},
		{
			// ln(3) == 1.0986122886681098
			name:     "second attempt",
			interval: interval,
			attempt:  2,
			want:     1098612288 * time.Nanosecond,
		},
		{
			// ln(4) == 1.3862943611198906
			name:     "third attempt",
			interval: interval,
			attempt:  3,
			want:     1386294361 * time.Nanosecond,
		},
		{
			// ln(10) == 2.302585092994046
			name:     "ninth attempt",
			interval: interval,
			attempt:  9,
			want:     2302585092 * time.Nanosecond,
		},
		{
			// ln(100) == 4.605170185988092
			name:     "ninety-ninth attempt",
			interval: interval,
			attempt:  99,
			want:     4605170185 * time.Nanosecond,
		},
		{
			// Same formula for a non-unit interval: 10s * ln(2).
			name:     "custom interval",
			interval: 10 * time.Second,
			attempt:  1,
			want:     6931471805 * time.Nanosecond,
		},
		{
			// 10s * ln(3).
			name:     "custom interval second attempt",
			interval: 10 * time.Second,
			attempt:  2,
			want:     10986122886 * time.Nanosecond,
		},
	}

	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			b := Logarithmic{}
			if got := b.Next(c.interval, c.attempt); got != c.want {
				t.Fatalf("Next(%v, %d) = %v, want %v", c.interval, c.attempt, got, c.want)
			}
		})
	}
}
