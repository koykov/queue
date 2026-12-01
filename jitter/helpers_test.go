package jitter

import (
	"github.com/koykov/queue/rng"
)

type stuckRNG struct {
	rng.Interface
	// v is returned by every Int63n call. It must fit into [0, n).
	v int64
}

func (r stuckRNG) Int63n(n int64) int64 {
	if n <= 0 {
		// Mirror math/rand behaviour for a non-positive argument.
		panic("invalid argument to Int63n")
	}
	if r.v < 0 || r.v >= n {
		panic("stuckRNG: configured value is outside [0, n)")
	}
	return r.v
}

type stuckSource struct {
	v int64
}

func (s stuckSource) Int63() int64   { return s.v }
func (s stuckSource) Uint64() uint64 { return uint64(s.v) }
func (s stuckSource) Seed(int64)     {}
