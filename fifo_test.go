package queue

import (
	"testing"
	"time"
)

func TestFIFO(t *testing.T) {
	mkstage := func(t *testing.T, capacity uint64) *fifo {
		t.Helper()
		e := &fifo{}
		if err := e.init(&Config{Capacity: capacity}); err != nil {
			t.Fatalf("fifo init: %v", err)
		}
		return e
	}

	t.Run("init", func(t *testing.T) {
		cases := []struct {
			name     string
			capacity uint64
		}{
			{name: "single slot", capacity: 1},
			{name: "small", capacity: 4},
			{name: "large", capacity: 10},
		}

		for _, c := range cases {
			t.Run(c.name, func(t *testing.T) {
				e := mkstage(t, c.capacity)
				defer func() { _ = e.close(false) }()

				if got, want := e.cap(), int(c.capacity); got != want {
					t.Fatalf("cap() = %d, want %d", got, want)
				}
				if got := e.size(); got != 0 {
					t.Fatalf("size() = %d, want 0", got)
				}
			})
		}
	})

	t.Run("enqueue", func(t *testing.T) {
		cases := []struct {
			name        string
			capacity    uint64
			prefill     int
			block       bool
			want        bool
			wantSize    int
			wantBlocked bool
		}{
			{
				name:     "non-blocking empty",
				capacity: 2,
				block:    false,
				want:     true,
				wantSize: 1,
			},
			{
				name:     "non-blocking not full",
				capacity: 2,
				prefill:  1,
				block:    false,
				want:     true,
				wantSize: 2,
			},
			{
				name:     "non-blocking full",
				capacity: 2,
				prefill:  2,
				block:    false,
				want:     false,
				wantSize: 2,
			},
			{
				name:     "blocking not full",
				capacity: 2,
				prefill:  1,
				block:    true,
				want:     true,
				wantSize: 2,
			},
			{
				name:        "blocking full",
				capacity:    2,
				prefill:     2,
				block:       true,
				wantBlocked: true,
				wantSize:    2,
			},
		}

		for _, c := range cases {
			t.Run(c.name, func(t *testing.T) {
				e := mkstage(t, c.capacity)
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
		const n = 8

		e := mkstage(t, n)
		defer func() { _ = e.close(false) }()

		for i := 0; i < n; i++ {
			if !e.enqueue(&item{payload: i}, false) {
				t.Fatalf("enqueue #%d failed", i)
			}
		}

		for i := 0; i < n; i++ {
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
				e := mkstage(t, 4)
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
				e := mkstage(t, 3)
				for i := 0; i < 3; i++ {
					if !e.enqueue(&item{payload: i}, false) {
						t.Fatalf("enqueue #%d failed", i)
					}
				}

				if err := e.close(c.force); err != nil {
					t.Fatalf("close(%v): %v", c.force, err)
				}

				for i := 0; i < 3; i++ {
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
				if got := e.cap(); got != 3 {
					t.Fatalf("cap() = %d, want 3", got)
				}
			})
		}
	})
}
