package jitter

import (
	"testing"
	"time"

	"github.com/koykov/queue/rng"
)

func TestHalf(t *testing.T) {
	const (
		interval = 100 * time.Millisecond
		half     = interval / 2
	)

	cases := []struct {
		name      string
		interval  time.Duration
		gen       rng.Interface
		want      time.Duration
		lo, hi    time.Duration
		wantPanic bool
	}{
		{
			name:     "zero draw returns half",
			interval: interval,
			gen:      stuckRNG{v: 0},
			want:     half,
		},
		{
			name:     "middle draw",
			interval: interval,
			gen:      stuckRNG{v: int64(half / 2)},
			want:     half + half/2,
		},
		{
			name:     "last nanosecond",
			interval: interval,
			gen:      stuckRNG{v: int64(half) - 1},
			want:     interval - time.Nanosecond,
		},
		{
			name:     "odd interval truncates half",
			interval: 3 * time.Nanosecond,
			gen:      stuckRNG{v: 0},
			want:     time.Nanosecond,
		},
		{
			name:     "default rng stays in range",
			interval: interval,
			lo:       half,
			hi:       interval,
		},
		{
			name:      "single nanosecond panics",
			interval:  time.Nanosecond,
			wantPanic: true,
		},
		{
			name:      "zero interval panics",
			interval:  0,
			wantPanic: true,
		},
	}

	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			j := &Half{RNG: c.gen}
			if c.wantPanic {
				defer func() {
					if recover() == nil {
						t.Fatalf("Apply(%v) did not panic", c.interval)
					}
				}()
				_ = j.Apply(c.interval)
				return
			}
			if c.gen != nil {
				if got := j.Apply(c.interval); got != c.want {
					t.Fatalf("Apply(%v) = %v, want %v", c.interval, got, c.want)
				}
				return
			}
			// Default RNG is random, so only the contract can be checked.
			for i := 0; i < 1000; i++ {
				if got := j.Apply(c.interval); got < c.lo || got >= c.hi {
					t.Fatalf("Apply #%d (%v) = %v, want in [%v, %v)", i, c.interval, got, c.lo, c.hi)
				}
			}
		})
	}
}
