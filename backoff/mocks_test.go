package backoff

import (
	"github.com/koykov/queue/rng"
)

type mockRNG struct {
	rng.Interface
	// v is returned by every Int63n call. It must fit into [0, n).
	v int64
}

func (r mockRNG) Int63n(n int64) int64 {
	if n <= 0 {
		// Mirror math/rand behaviour for a non-positive argument.
		panic("invalid argument to Int63n")
	}
	if r.v < 0 || r.v >= n {
		panic("mockRNG: configured value is outside [0, n)")
	}
	return r.v
}
