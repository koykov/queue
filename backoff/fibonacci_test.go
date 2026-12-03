package backoff

import (
	"math"
	"testing"
	"time"
)

func TestFibonacci(t *testing.T) {
	const (
		interval = time.Second
		day      = 24 * time.Hour
		unit     = time.Nanosecond
	)

	cases := []struct {
		name     string
		interval time.Duration
		attempt  int
		max      time.Duration
		want     time.Duration
	}{
		{
			name:     "zero attempt",
			interval: unit,
			attempt:  0,
			want:     0,
		},
		{
			name:     "first attempt",
			interval: unit,
			attempt:  1,
			want:     unit,
		},
		{
			name:     "second attempt",
			interval: unit,
			attempt:  2,
			want:     unit,
		},
		{
			name:     "third attempt",
			interval: unit,
			attempt:  3,
			want:     2 * unit,
		},
		{
			name:     "fifth attempt",
			interval: unit,
			attempt:  5,
			want:     5 * unit,
		},
		{
			name:     "tenth attempt",
			interval: unit,
			attempt:  10,
			want:     55 * unit,
		},
		{
			name:     "twelfth attempt",
			interval: time.Millisecond,
			attempt:  12,
			want:     144 * time.Millisecond,
		},
		{
			name:     "custom limit not reached",
			interval: time.Millisecond,
			attempt:  20,
			max:      day,
			want:     6765 * time.Millisecond,
		},
		{
			// F(92) is the last table value that fits into time.Duration
			// with a one nanosecond interval.
			name:     "table end",
			interval: unit,
			attempt:  92,
			max:      time.Duration(math.MaxInt64),
			want:     time.Duration(7540113804746346429),
		},
		{
			// The attempt equal to the table length must be handled by the
			// limit, not by the table lookup.
			name:     "table length",
			interval: interval,
			attempt:  93,
			want:     day,
		},
		{
			name:     "over the table",
			interval: interval,
			attempt:  1000,
			want:     day,
		},
		{
			name:     "over default limit",
			interval: interval,
			attempt:  60,
			want:     day,
		},
		{
			name:     "custom limit",
			interval: time.Millisecond,
			attempt:  20,
			max:      time.Second,
			want:     time.Second,
		},
		{
			name:     "zero interval",
			interval: 0,
			attempt:  5,
			want:     0,
		},
		{
			name:     "negative attempt",
			interval: interval,
			attempt:  -1,
			want:     0,
		},
	}

	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			b := Fibonacci{MaxDelay: c.max}
			if got := b.Next(c.interval, c.attempt); got != c.want {
				t.Fatalf("Next(%v, %d) = %v, want %v", c.interval, c.attempt, got, c.want)
			}
		})
	}
}
