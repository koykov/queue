package backoff

import (
	"testing"
	"time"

	"github.com/koykov/queue/rng"
)

func TestRandom(t *testing.T) {
	const interval = 100 * time.Millisecond

	cases := []struct {
		name      string
		interval  time.Duration
		attempt   int
		gen       rng.Interface
		want      time.Duration
		wantPanic bool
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
			name:      "zero interval panics",
			interval:  0,
			gen:       mockRNG{v: 0},
			wantPanic: true,
		},
		{
			// Unlike the jitter implementations Random has no default RNG.
			name:      "nil rng panics",
			interval:  interval,
			wantPanic: true,
		},
	}

	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			b := &Random{RNG: c.gen}
			if c.wantPanic {
				defer func() {
					if recover() == nil {
						t.Fatalf("Next(%v, %d) did not panic", c.interval, c.attempt)
					}
				}()
				_ = b.Next(c.interval, c.attempt)
				return
			}
			if got := b.Next(c.interval, c.attempt); got != c.want {
				t.Fatalf("Next(%v, %d) = %v, want %v", c.interval, c.attempt, got, c.want)
			}
		})
	}
}
