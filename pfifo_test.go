package queue

import (
	"testing"
	"time"
)

func TestPFIFO(t *testing.T) {
	mkstage := func(t *testing.T, capacity uint64, streams uint32) *pfifo {
		t.Helper()
		e := &pfifo{}
		if err := e.init(&Config{Capacity: capacity, Streams: streams}); err != nil {
			t.Fatalf("pfifo init: %v", err)
		}
		return e
	}

	t.Run("init", func(t *testing.T) {
		cases := []struct {
			name          string
			capacity      uint64
			streams       uint32
			wantStreams   uint64
			wantCap       int
			wantPerStream int
		}{
			{
				name:          "no streams",
				capacity:      8,
				streams:       0,
				wantStreams:   1,
				wantCap:       8,
				wantPerStream: 8,
			},
			{
				name:          "single stream",
				capacity:      8,
				streams:       1,
				wantStreams:   1,
				wantCap:       8,
				wantPerStream: 8,
			},
			{
				name:          "even split",
				capacity:      8,
				streams:       4,
				wantStreams:   4,
				wantCap:       8,
				wantPerStream: 2,
			},
			{
				name:          "truncated capacity",
				capacity:      10,
				streams:       4,
				wantStreams:   4,
				wantCap:       8,
				wantPerStream: 2,
			},
			{
				name:          "streams exceed capacity",
				capacity:      2,
				streams:       4,
				wantStreams:   4,
				wantCap:       0,
				wantPerStream: 0,
			},
		}

		for _, c := range cases {
			t.Run(c.name, func(t *testing.T) {
				e := mkstage(t, c.capacity, c.streams)
				defer func() { _ = e.close(false) }()

				if got := e.m; got != c.wantStreams {
					t.Fatalf("streams = %d, want %d", got, c.wantStreams)
				}
				if got := len(e.pool); got != int(c.wantStreams) {
					t.Fatalf("len(pool) = %d, want %d", got, c.wantStreams)
				}
				if got := e.cap(); got != c.wantCap {
					t.Fatalf("cap() = %d, want %d", got, c.wantCap)
				}
				for i := 0; i < len(e.pool); i++ {
					if got := cap(e.pool[i]); got != c.wantPerStream {
						t.Fatalf("cap(pool[%d]) = %d, want %d", i, got, c.wantPerStream)
					}
				}
				if got := e.size(); got != 0 {
					t.Fatalf("size() = %d, want 0", got)
				}
			})
		}
	})

	t.Run("round robin", func(t *testing.T) {
		const (
			capacity = 8
			streams  = 4
		)

		e := mkstage(t, capacity, streams)
		defer func() { _ = e.close(false) }()

		for i := 0; i < streams; i++ {
			if !e.enqueue(&item{payload: i}, false) {
				t.Fatalf("enqueue #%d failed", i)
			}
		}
		for i := 0; i < streams; i++ {
			if got := len(e.pool[i]); got != 1 {
				t.Fatalf("len(pool[%d]) = %d, want 1", i, got)
			}
		}
		if got := e.size(); got != streams {
			t.Fatalf("size() = %d, want %d", got, streams)
		}

		for i := 0; i < streams; i++ {
			if !e.enqueue(&item{payload: streams + i}, false) {
				t.Fatalf("enqueue #%d failed", streams+i)
			}
		}
		for i := 0; i < streams; i++ {
			if got := len(e.pool[i]); got != capacity/streams {
				t.Fatalf("len(pool[%d]) = %d, want %d", i, got, capacity/streams)
			}
		}
		if e.enqueue(&item{payload: "full"}, false) {
			t.Fatal("enqueue to the full queue = true, want false")
		}
	})

	t.Run("enqueue", func(t *testing.T) {
		cases := []struct {
			name        string
			capacity    uint64
			streams     uint32
			prefill     int
			block       bool
			want        bool
			wantSize    int
			wantBlocked bool
		}{
			{
				name:     "non-blocking empty",
				capacity: 4,
				streams:  2,
				block:    false,
				want:     true,
				wantSize: 1,
			},
			{
				name:     "non-blocking not full",
				capacity: 4,
				streams:  2,
				prefill:  2,
				block:    false,
				want:     true,
				wantSize: 3,
			},
			{
				name:     "non-blocking full",
				capacity: 4,
				streams:  2,
				prefill:  4,
				block:    false,
				want:     false,
				wantSize: 4,
			},
			{
				name:     "blocking not full",
				capacity: 4,
				streams:  2,
				prefill:  2,
				block:    true,
				want:     true,
				wantSize: 3,
			},
			{
				name:        "blocking full",
				capacity:    4,
				streams:     2,
				prefill:     4,
				block:       true,
				wantBlocked: true,
				wantSize:    4,
			},
		}

		for _, c := range cases {
			t.Run(c.name, func(t *testing.T) {
				e := mkstage(t, c.capacity, c.streams)
				defer func() { _ = e.close(false) }()

				for i := 0; i < c.prefill; i++ {
					if !e.enqueue(&item{payload: i}, false) {
						t.Fatalf("prefill #%d failed", i)
					}
				}

				if c.wantBlocked {
					done := make(chan bool, 1)
					go func() { done <- e.enqueue(&item{payload: "blocked"}, true) }()

					select {
					case <-done:
						t.Fatal("blocking enqueue did not block on the full queue")
					case <-time.After(50 * time.Millisecond):
					}

					if _, ok := e.dequeue(); !ok {
						t.Fatal("dequeue from the full queue returned !ok")
					}
					select {
					case got := <-done:
						if !got {
							t.Fatal("blocking enqueue = false, want true")
						}
					case <-time.After(time.Second):
						t.Fatal("blocking enqueue did not unblock")
					}
				} else {
					if got := e.enqueue(&item{payload: "x"}, c.block); got != c.want {
						t.Fatalf("enqueue = %v, want %v", got, c.want)
					}
				}

				if got := e.size(); got != c.wantSize {
					t.Fatalf("size() = %d, want %d", got, c.wantSize)
				}
			})
		}
	})

	t.Run("order", func(t *testing.T) {
		cases := []struct {
			name     string
			capacity uint64
			streams  uint32
			n        int
		}{
			{name: "single stream", capacity: 8, streams: 1, n: 8},
			{name: "parallel streams", capacity: 8, streams: 4, n: 8},
		}

		for _, c := range cases {
			t.Run(c.name, func(t *testing.T) {
				e := mkstage(t, c.capacity, c.streams)
				defer func() { _ = e.close(false) }()

				for i := 0; i < c.n; i++ {
					if !e.enqueue(&item{payload: i}, false) {
						t.Fatalf("enqueue #%d failed", i)
					}
				}

				for i := 0; i < c.n; i++ {
					itm, ok := e.dequeue()
					if !ok {
						t.Fatalf("dequeue #%d returned !ok", i)
					}
					if itm.payload != i {
						t.Fatalf("dequeue #%d payload = %v, want %d", i, itm.payload, i)
					}
				}

				if got := e.size(); got != 0 {
					t.Fatalf("size() = %d, want 0", got)
				}
			})
		}
	})

	t.Run("dequeue sq", func(t *testing.T) {
		cases := []struct {
			name string
			subq uint32
		}{
			{name: "first", subq: 0},
			{name: "second", subq: 1},
			{name: "out of range", subq: 100},
		}

		for _, c := range cases {
			t.Run(c.name, func(t *testing.T) {
				e := mkstage(t, 8, 4)
				defer func() { _ = e.close(false) }()

				for i := 0; i < 3; i++ {
					if !e.enqueue(&item{payload: i}, false) {
						t.Fatalf("enqueue #%d failed", i)
					}
				}

				itm, ok := e.dequeueSQ(c.subq)
				if !ok || itm.payload != 0 {
					t.Fatalf("dequeueSQ(%d) = (%v, %v), want (0, true)", c.subq, itm.payload, ok)
				}
				itm, ok = e.dequeue()
				if !ok || itm.payload != 1 {
					t.Fatalf("dequeue() = (%v, %v), want (1, true)", itm.payload, ok)
				}
			})
		}
	})

	t.Run("size and cap", func(t *testing.T) {
		e := mkstage(t, 6, 3)
		defer func() { _ = e.close(false) }()

		if got := e.cap(); got != 6 {
			t.Fatalf("cap() = %d, want 6", got)
		}
		if got := e.size(); got != 0 {
			t.Fatalf("size() = %d, want 0", got)
		}

		for i := 0; i < 4; i++ {
			if !e.enqueue(&item{payload: i}, false) {
				t.Fatalf("enqueue #%d failed", i)
			}
		}
		if got := e.size(); got != 4 {
			t.Fatalf("size() = %d, want 4", got)
		}

		if _, ok := e.dequeue(); !ok {
			t.Fatal("dequeue returned !ok")
		}
		if got := e.size(); got != 3 {
			t.Fatalf("size() = %d, want 3", got)
		}
	})

	t.Run("unbuffered streams", func(t *testing.T) {
		e := mkstage(t, 2, 4)
		defer func() { _ = e.close(false) }()

		if got := e.cap(); got != 0 {
			t.Fatalf("cap() = %d, want 0", got)
		}
		for i := 0; i < 4; i++ {
			if e.enqueue(&item{payload: i}, false) {
				t.Fatalf("non-blocking enqueue #%d to an unbuffered stream = true, want false", i)
			}
		}
		if got := e.size(); got != 0 {
			t.Fatalf("size() = %d, want 0", got)
		}

		done := make(chan bool, 1)
		go func() { done <- e.enqueue(&item{payload: "x"}, true) }()

		itm, ok := e.dequeue()
		if !ok || itm.payload != "x" {
			t.Fatalf("dequeue() = (%v, %v), want (x, true)", itm.payload, ok)
		}
		select {
		case got := <-done:
			if !got {
				t.Fatal("blocking enqueue = false, want true")
			}
		case <-time.After(time.Second):
			t.Fatal("blocking enqueue did not unblock")
		}
	})

	t.Run("concurrent dequeue", func(t *testing.T) {
		e := mkstage(t, 2, 2)
		closed := false
		defer func() {
			if !closed {
				_ = e.close(false)
			}
		}()

		if !e.enqueue(&item{payload: "a"}, false) || !e.enqueue(&item{payload: "b"}, false) {
			t.Fatal("prefill failed")
		}
		if e.enqueue(&item{payload: "leaked"}, false) {
			t.Fatal("enqueue to the full queue = true, want false")
		}

		for _, want := range []string{"a", "b"} {
			itm, ok := e.dequeue()
			if !ok || itm.payload != want {
				t.Fatalf("dequeue() = (%v, %v), want (%s, true)", itm.payload, ok, want)
			}
		}

		if !e.enqueue(&item{payload: "d"}, false) {
			t.Fatal("enqueue failed")
		}

		type result struct {
			itm item
			ok  bool
		}
		results := make(chan result, 2)
		for i := 0; i < 2; i++ {
			go func() {
				itm, ok := e.dequeue()
				results <- result{itm: itm, ok: ok}
			}()
		}

		select {
		case r := <-results:
			if !r.ok || r.itm.payload != "d" {
				t.Fatalf("dequeue() = (%v, %v), want (d, true)", r.itm.payload, r.ok)
			}
		case <-time.After(time.Second):
			t.Fatal("no worker dequeued the item from the shifted stream")
		}

		if err := e.close(false); err != nil {
			t.Fatalf("close: %v", err)
		}
		closed = true
		select {
		case r := <-results:
			if r.ok {
				t.Fatalf("dequeue after close = (%v, true), want (_, false)", r.itm.payload)
			}
		case <-time.After(time.Second):
			t.Fatal("blocked dequeue was not released by close")
		}
	})

	t.Run("close", func(t *testing.T) {
		cases := []struct {
			name  string
			force bool
		}{
			{name: "graceful", force: false},
			{name: "force", force: true},
		}

		for _, c := range cases {
			t.Run(c.name, func(t *testing.T) {
				e := mkstage(t, 4, 2)
				for i := 0; i < 4; i++ {
					if !e.enqueue(&item{payload: i}, false) {
						t.Fatalf("enqueue #%d failed", i)
					}
				}

				if err := e.close(c.force); err != nil {
					t.Fatalf("close(%v): %v", c.force, err)
				}

				for i := 0; i < 4; i++ {
					itm, ok := e.dequeue()
					if !ok {
						t.Fatalf("dequeue #%d returned !ok after close", i)
					}
					if itm.payload != i {
						t.Fatalf("dequeue #%d payload = %v, want %d", i, itm.payload, i)
					}
				}

				if itm, ok := e.dequeue(); ok {
					t.Fatalf("dequeue from the closed queue = (%v, true), want (_, false)", itm.payload)
				}
				if got := e.size(); got != 0 {
					t.Fatalf("size() = %d, want 0", got)
				}
				if got := e.cap(); got != 4 {
					t.Fatalf("cap() = %d, want 4", got)
				}
			})
		}
	})
}
