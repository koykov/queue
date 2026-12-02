package backoff

import (
	"testing"
	"time"
)

func TestLinear(t *testing.T) {
	const interval = time.Second

	cases := []struct {
		name     string
		interval time.Duration
		attempt  int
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
			want:     2 * interval,
		},
		{
			name:     "fifth attempt",
			interval: interval,
			attempt:  5,
			want:     5 * interval,
		},
		{
			name:     "custom interval",
			interval: 250 * time.Millisecond,
			attempt:  4,
			want:     time.Second,
		},
	}

	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			b := Linear{}
			if got := b.Next(c.interval, c.attempt); got != c.want {
				t.Fatalf("Next(%v, %d) = %v, want %v", c.interval, c.attempt, got, c.want)
			}
		})
	}
}
