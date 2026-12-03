package backoff

import (
	"testing"
	"time"

	"github.com/koykov/queue/rng"
)

func TestRandom(t *testing.T) {
	const interval = 100 * time.Millisecond

	cases := []struct {
		name     string
		interval time.Duration
		attempt  int
		gen      rng.Interface
		want     time.Duration
		lo, hi   time.Duration
	}{
		{
			name:     "zero draw",
			interval: interval,
			gen:      mockRNG{v: 0},
			want:     interval / 2,
		},
		{
			name:     "middle draw",
			interval: interval,
			gen:      mockRNG{v: int64(interval / 2)},
			want:     interval,
		},
		{
			name:     "last nanosecond",
			interval: interval,
			gen:      mockRNG{v: int64(interval) - 1},
			want:     interval/2 + interval - 1,
		},
		{
			// Attempt is not used by the random backoff.
			name:     "attempt is ignored",
			interval: interval,
			attempt:  10,
			gen:      mockRNG{v: 0},
			want:     interval / 2,
		},
		{
			// Without an explicit RNG a math/rand based pool is used.
			name:     "default rng stays in range",
			interval: interval,
			lo:       interval / 2,
			hi:       interval/2 + interval,
		},
		{
			name:     "zero interval",
			interval: 0,
			gen:      mockRNG{v: 0},
			want:     0,
		},
		{
			name:     "negative interval",
			interval: -interval,
			gen:      mockRNG{v: 0},
			want:     0,
		},
	}

	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			b := &Random{RNG: c.gen}
			if c.gen != nil {
				if got := b.Next(c.interval, c.attempt); got != c.want {
					t.Fatalf("Next(%v, %d) = %v, want %v", c.interval, c.attempt, got, c.want)
				}
				return
			}
			for i := 0; i < 1000; i++ {
				if got := b.Next(c.interval, c.attempt); got < c.lo || got >= c.hi {
					t.Fatalf("Next #%d (%v, %d) = %v, want in [%v, %v)", i, c.interval, c.attempt, got, c.lo, c.hi)
				}
			}
		})
	}
}
