package jitter

import (
	"math/rand"
	"testing"
	"time"
)

func TestDecorrelated(t *testing.T) {
	const interval = 100 * time.Millisecond

	cases := []struct {
		name      string
		interval  time.Duration
		draw      int64
		min, max  time.Duration
		calls     int
		noNew     bool
		want      time.Duration
		wantPanic bool
	}{
		{
			name:     "within bounds",
			interval: interval,
			draw:     int64(interval),
			max:      time.Second,
			want:     interval,
		},
		{
			name:     "zero draw",
			interval: interval,
			draw:     0,
			max:      time.Second,
			want:     0,
		},
		{
			name:     "clamped to min",
			interval: interval,
			draw:     int64(10 * time.Millisecond),
			min:      time.Second,
			max:      2 * time.Second,
			want:     time.Second,
		},
		{
			name:     "clamped to max",
			interval: interval,
			draw:     int64(200 * time.Millisecond),
			max:      150 * time.Millisecond,
			want:     150 * time.Millisecond,
		},
		{
			name:     "min equals max",
			interval: interval,
			draw:     int64(50 * time.Millisecond),
			min:      75 * time.Millisecond,
			max:      75 * time.Millisecond,
			want:     75 * time.Millisecond,
		},
		{
			name:     "zero max clamps to zero",
			interval: interval,
			draw:     int64(50 * time.Millisecond),
			want:     0,
		},
		{
			name:     "repeated calls",
			interval: interval,
			draw:     int64(10 * time.Millisecond),
			min:      time.Second,
			max:      2 * time.Second,
			calls:    100,
			want:     time.Second,
		},
		{
			// The default source is time seeded, but the first draw is still
			// bounded by 3*interval, hence it is clamped to Min.
			name:     "default source",
			interval: interval,
			min:      time.Second,
			max:      2 * time.Second,
			noNew:    true,
			want:     time.Second,
		},
		{
			name:      "zero interval panics",
			interval:  0,
			draw:      0,
			max:       time.Second,
			wantPanic: true,
		},
		{
			name:      "negative interval panics",
			interval:  -time.Millisecond,
			draw:      0,
			max:       time.Second,
			wantPanic: true,
		},
	}

	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			j := &Decorrelated{
				Min: c.min,
				Max: c.max,
			}
			if !c.noNew {
				// A fixed source makes the first draw deterministic:
				// rand.Int63n(3*interval) returns draw%(3*interval).
				j.New = func() rand.Source64 { return stuckSource{v: c.draw} }
			}
			if c.wantPanic {
				defer func() {
					if recover() == nil {
						t.Fatalf("Apply(%v) did not panic", c.interval)
					}
				}()
				_ = j.Apply(c.interval)
				return
			}
			calls := c.calls
			if calls == 0 {
				calls = 1
			}
			for i := 0; i < calls; i++ {
				if got := j.Apply(c.interval); got != c.want {
					t.Fatalf("Apply #%d (%v) = %v, want %v", i, c.interval, got, c.want)
				}
			}
		})
	}
}
