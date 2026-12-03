package backoff

import (
	"testing"
	"time"
)

func TestQuadratic(t *testing.T) {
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
			want:     0,
		},
		{
			name:     "first attempt",
			interval: interval,
			attempt:  1,
			want:     interval,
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
			want:     9 * interval,
		},
		{
			name:     "tenth attempt",
			interval: interval,
			attempt:  10,
			want:     100 * interval,
		},
		{
			name:     "custom interval",
			interval: 100 * time.Millisecond,
			attempt:  3,
			want:     900 * time.Millisecond,
		},
		{
			name:     "last attempt under default limit",
			interval: interval,
			attempt:  293,
			want:     85849 * interval,
		},
		{
			name:     "over default limit",
			interval: interval,
			attempt:  294,
			want:     day,
		},
		{
			name:     "custom limit not reached",
			interval: interval,
			attempt:  7,
			max:      time.Minute,
			want:     49 * interval,
		},
		{
			name:     "custom limit",
			interval: interval,
			attempt:  8,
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
			b := Quadratic{MaxDelay: c.max}
			if got := b.Next(c.interval, c.attempt); got != c.want {
				t.Fatalf("Next(%v, %d) = %v, want %v", c.interval, c.attempt, got, c.want)
			}
		})
	}
}
