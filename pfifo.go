package queue

import (
	"math"
	"sync/atomic"

	"golang.org/x/sys/cpu"
)

// Parallel FIFO engine implementation.
type pfifo struct {
	pool []chan item
	m    uint64
	_    cpu.CacheLinePad
	c    atomic.Uint64
	_    cpu.CacheLinePad
	o    atomic.Uint64
}

func (e *pfifo) init(config *Config) error {
	var inst uint64
	if inst = uint64(config.Streams); inst == 0 {
		inst = 1
	}
	cap_ := config.Capacity / inst
	for i := uint64(0); i < inst; i++ {
		e.pool = append(e.pool, make(chan item, cap_))
	}
	e.c.Store(math.MaxUint64)
	e.o.Store(math.MaxUint64)
	e.m = inst
	return nil
}

func (e *pfifo) enqueue(itm *item, block bool) bool {
	idx := e.c.Add(1) % e.m
	if !block {
		select {
		case e.pool[idx] <- *itm:
			return true
		default:
			return false
		}
	}
	e.pool[idx] <- *itm
	return true
}

func (e *pfifo) dequeue() (item, bool) {
	idx := e.o.Add(1) % e.m
	itm, ok := <-e.pool[idx]
	return itm, ok
}

func (e *pfifo) dequeueSQ(_ uint32) (item, bool) {
	return e.dequeue()
}

func (e *pfifo) size() (r int) {
	for i := uint64(0); i < e.m; i++ {
		r += len(e.pool[i])
	}
	return
}

func (e *pfifo) cap() (r int) {
	for i := uint64(0); i < e.m; i++ {
		r += cap(e.pool[i])
	}
	return
}

func (e *pfifo) close(_ bool) error {
	for i := uint64(0); i < e.m; i++ {
		close(e.pool[i])
	}
	return nil
}
