package backoff

import (
	"testing"
	"time"
)

func TestExponential(t *testing.T) {
	const (
		interval = time.Second
		day      = 24 * time.Hour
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
			interval: interval,
			attempt:  0,
			want:     interval,
		},
		{
			name:     "first attempt",
			interval: interval,
			attempt:  1,
			want:     2 * interval,
		},
		{
			name:     "second attempt",
			interval: interval,
			attempt:  2,
			want:     4 * interval,
		},
		{
			name:     "third attempt",
			interval: interval,
			attempt:  3,
			want:     8 * interval,
		},
		{
			name:     "tenth attempt",
			interval: interval,
			attempt:  10,
			want:     1024 * interval,
		},
		{
			name:     "custom interval",
			interval: 250 * time.Millisecond,
			attempt:  3,
			want:     2 * time.Second,
		},
		{
			name:     "last attempt under default limit",
			interval: interval,
			attempt:  16,
			want:     65536 * interval,
		},
		{
			name:     "over default limit",
			interval: interval,
			attempt:  17,
			want:     day,
		},
		{
			// Guards the 2^attempt shift before it overflows.
			name:     "huge attempt",
			interval: interval,
			attempt:  1000,
			want:     day,
		},
		{
			name:     "custom limit not reached",
			interval: interval,
			attempt:  5,
			max:      time.Minute,
			want:     32 * interval,
		},
		{
			name:     "custom limit",
			interval: interval,
			attempt:  6,
			max:      time.Minute,
			want:     time.Minute,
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
			b := Exponential{MaxDelay: c.max}
			if got := b.Next(c.interval, c.attempt); got != c.want {
				t.Fatalf("Next(%v, %d) = %v, want %v", c.interval, c.attempt, got, c.want)
			}
		})
	}
}
