package backoff

import (
	"testing"
	"time"
)

func TestQuadratic(t *testing.T) {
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
	}

	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			b := Quadratic{}
			if got := b.Next(c.interval, c.attempt); got != c.want {
				t.Fatalf("Next(%v, %d) = %v, want %v", c.interval, c.attempt, got, c.want)
			}
		})
	}
}
