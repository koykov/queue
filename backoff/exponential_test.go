package backoff

import (
	"testing"
	"time"
)

func TestExponential(t *testing.T) {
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
	}

	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			b := Exponential{}
			if got := b.Next(c.interval, c.attempt); got != c.want {
				t.Fatalf("Next(%v, %d) = %v, want %v", c.interval, c.attempt, got, c.want)
			}
		})
	}
}
