package queue

import (
	"sync/atomic"
	"testing"
	"time"

	"github.com/koykov/queue/qos"
)

type mockEval struct {
	p uint
}

func (e mockEval) Eval(_ any) uint { return e.p }

func TestPQ(t *testing.T) {
	mkconfig := func(eval qos.PriorityEvaluator) *qos.Config {
		return qos.New(qos.RR, eval).
			SetEgressCapacity(8).
			AddQueue(qos.Queue{Name: "a", Capacity: 4, Weight: 1}).
			AddQueue(qos.Queue{Name: "b", Capacity: 4, Weight: 1})
	}

	mkstage := func(t *testing.T, qc *qos.Config) *pq {
		t.Helper()
		if err := qc.Validate(); err != nil {
			t.Fatalf("qos validate: %v", err)
		}
		e := &pq{}
		if err := e.init(&Config{QoS: qc, MetricsWriter: DummyMetrics{}}); err != nil {
			t.Fatalf("pq init: %v", err)
		}
		return e
	}

	cancelfn := func(t *testing.T, e *pq) {
		t.Helper()
		e.cancel()
		waitCond(t, func() bool { return atomic.LoadInt32(&e.ew) == 0 })
	}

	cleanfn := func(t *testing.T, e *pq) {
		t.Helper()
		for i := range e.subq {
			for len(e.subq[i]) > 0 {
				_, _ = e.dequeueSQ(uint32(i))
			}
		}
		for e.egress.size() > 0 {
			_, _ = e.dequeue()
		}
		if err := e.close(false); err != nil {
			t.Fatalf("close: %v", err)
		}
	}

	t.Run("init", func(t *testing.T) {
		t.Run("no qos", func(t *testing.T) {
			e := &pq{}
			if err := e.init(&Config{}); err != qos.ErrNoConfig {
				t.Fatalf("init error = %v, want %v", err, qos.ErrNoConfig)
			}
		})

		cases := []struct {
			name        string
			streams     uint32
			workers     uint32
			wantCap     int
			wantStreams int
			wantNames   []string
			wantWorkers int32
		}{
			{
				name:        "default",
				wantCap:     16,
				wantStreams: 1,
				wantNames:   []string{"egress"},
				wantWorkers: 1,
			},
			{
				name:        "multiple streams",
				streams:     3,
				wantCap:     16,
				wantStreams: 3,
				wantNames:   []string{"egress0", "egress1", "egress2"},
				wantWorkers: 1,
			},
			{
				name:        "multiple workers",
				workers:     2,
				wantCap:     16,
				wantStreams: 1,
				wantNames:   []string{"egress"},
				wantWorkers: 2,
			},
		}

		for _, c := range cases {
			t.Run(c.name, func(t *testing.T) {
				qc := mkconfig(qos.DummyPriorityEvaluator{})
				qc.Egress.Streams = c.streams
				qc.Egress.Workers = c.workers

				e := mkstage(t, qc)
				if got := e.cap(); got != c.wantCap {
					t.Fatalf("cap() = %d, want %d", got, c.wantCap)
				}
				if got := len(e.subq); got != 2 {
					t.Fatalf("len(subq) = %d, want 2", got)
				}
				if got := len(e.egress.pool); got != c.wantStreams {
					t.Fatalf("len(egress.pool) = %d, want %d", got, c.wantStreams)
				}
				if got := len(e.egress.name); got != len(c.wantNames) {
					t.Fatalf("len(egress.name) = %d, want %d", got, len(c.wantNames))
				}
				for i, want := range c.wantNames {
					if got := e.egress.name[i]; got != want {
						t.Fatalf("egress.name[%d] = %q, want %q", i, got, want)
					}
				}
				if got := atomic.LoadInt32(&e.ew); got != c.wantWorkers {
					t.Fatalf("egress workers = %d, want %d", got, c.wantWorkers)
				}
				if got := e.size(); got != 0 {
					t.Fatalf("size() = %d, want 0", got)
				}

				cancelfn(t, e)
				cleanfn(t, e)
			})
		}
	})

	t.Run("priority table", func(t *testing.T) {
		expectIPT := [100]uint32{
			0, 0, 0, 0, 0, 0, 0, 1, 1, 1, 1, 1, 1, 1, 1, 1, 1, 1, 1, 1, 1, 1, 1, 1, 1, 1, 1, 1, 1, 1, 1, 2, 2, 2, 2, 2,
			2, 2, 2, 2, 2, 2, 2, 2, 2, 2, 2, 2, 2, 2, 2, 2, 2, 2, 2, 2, 2, 2, 2, 2, 2, 2, 2, 2, 2, 2, 2, 2, 2, 2, 2, 2,
			2, 2, 2, 2, 2, 2, 2, 2, 2, 2, 2, 2, 2, 2, 2, 2, 2, 2, 2, 2, 2, 2, 2, 2, 2, 2, 2, 2,
		}
		expectEPT := [100]uint32{
			0, 1, 1, 1, 2, 2, 2, 2, 2, 2, 2, 2, 2, 2, 0, 1, 1, 1, 2, 2, 2, 2, 2, 2, 2, 2, 2, 2,
			0, 1, 1, 1, 2, 2, 2, 2, 2, 2, 2, 2, 2, 2, 0, 1, 1, 1, 2, 2, 2, 2, 2, 2, 2, 2, 2, 2,
			0, 1, 1, 1, 2, 2, 2, 2, 2, 2, 2, 2, 2, 2, 0, 1, 1, 1, 2, 2, 2, 2, 2, 2, 2, 2, 2, 2,
			0, 1, 1, 1, 2, 2, 2, 2, 2, 2, 2, 2, 2, 2, 0, 1,
		}
		qc := qos.New(qos.RR, qos.DummyPriorityEvaluator{}).
			AddQueue(qos.Queue{Name: "high", Capacity: 200, Weight: 120}).
			AddQueue(qos.Queue{Name: "medium", Capacity: 50, Weight: 400}).
			AddQueue(qos.Queue{Name: "low", Capacity: 750, Weight: 1200})

		e := mkstage(t, qc)
		cancelfn(t, e)
		defer cleanfn(t, e)

		if i, ok := e.assertPT(expectIPT, expectEPT); !ok {
			t.Fatalf("priority table mismatch at position %d", i)
		}
	})

	t.Run("enqueue routing", func(t *testing.T) {
		cases := []struct {
			name     string
			priority uint
			wantSubq uint32
		}{
			{name: "zero is clamped to one", priority: 0, wantSubq: 0},
			{name: "lowest", priority: 1, wantSubq: 0},
			{name: "last of the first queue", priority: 50, wantSubq: 0},
			{name: "first of the second queue", priority: 51, wantSubq: 1},
			{name: "highest", priority: 100, wantSubq: 1},
			{name: "above the limit", priority: 101, wantSubq: 1},
			{name: "far above the limit", priority: 250, wantSubq: 1},
		}

		for _, c := range cases {
			t.Run(c.name, func(t *testing.T) {
				e := mkstage(t, mkconfig(mockEval{p: c.priority}))
				cancelfn(t, e)
				defer cleanfn(t, e)

				itm := item{payload: "x"}
				if !e.enqueue(&itm, false) {
					t.Fatal("enqueue failed")
				}
				if itm.subqi != c.wantSubq {
					t.Fatalf("subqi = %d, want %d", itm.subqi, c.wantSubq)
				}
				for i := range e.subq {
					want := 0
					if uint32(i) == c.wantSubq {
						want = 1
					}
					if got := len(e.subq[i]); got != want {
						t.Fatalf("len(subq[%d]) = %d, want %d", i, got, want)
					}
				}

				got, ok := e.dequeueSQ(c.wantSubq)
				if !ok || got.payload != "x" {
					t.Fatalf("dequeueSQ(%d) = (%v, %v), want (x, true)", c.wantSubq, got.payload, ok)
				}
			})
		}
	})

	t.Run("enqueue full", func(t *testing.T) {
		qc := qos.New(qos.RR, mockEval{p: 1}).
			SetEgressCapacity(8).
			AddQueue(qos.Queue{Name: "a", Capacity: 1, Weight: 1}).
			AddQueue(qos.Queue{Name: "b", Capacity: 1, Weight: 1})

		e := mkstage(t, qc)
		cancelfn(t, e)
		defer cleanfn(t, e)

		if !e.enqueue(&item{payload: 1}, false) {
			t.Fatal("prefill failed")
		}
		if e.enqueue(&item{payload: 2}, false) {
			t.Fatal("enqueue to the full sub-queue = true, want false")
		}

		done := make(chan bool, 1)
		go func() { done <- e.enqueue(&item{payload: 3}, true) }()

		select {
		case <-done:
			t.Fatal("blocking enqueue did not block on the full sub-queue")
		case <-time.After(50 * time.Millisecond):
		}

		if itm, ok := e.dequeueSQ(0); !ok || itm.payload != 1 {
			t.Fatalf("dequeueSQ(0) = (%v, %v), want (1, true)", itm.payload, ok)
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

	t.Run("shift pq", func(t *testing.T) {
		e := mkstage(t, mkconfig(qos.DummyPriorityEvaluator{}))
		cancelfn(t, e)
		defer cleanfn(t, e)

		e.subq[1] <- item{payload: "b0"}
		e.subq[1] <- item{payload: "b1"}
		e.subq[0] <- item{payload: "a0"}

		var seq []any
		for e.shiftPQ() {
			itm, ok := e.dequeue()
			if !ok {
				t.Fatal("dequeue returned !ok")
			}
			seq = append(seq, itm.payload)
		}

		want := []any{"a0", "b0", "b1"}
		if len(seq) != len(want) {
			t.Fatalf("shifted %d items, want %d: %v", len(seq), len(want), seq)
		}
		for i := range want {
			if seq[i] != want[i] {
				t.Fatalf("shift order[%d] = %v, want %v (full: %v)", i, seq[i], want[i], seq)
			}
		}
	})

	t.Run("shift rr", func(t *testing.T) {
		e := mkstage(t, mkconfig(qos.DummyPriorityEvaluator{}))
		cancelfn(t, e)
		defer cleanfn(t, e)

		e.subq[0] <- item{payload: "a0"}
		e.subq[0] <- item{payload: "a1"}
		e.subq[1] <- item{payload: "b0"}
		e.subq[1] <- item{payload: "b1"}

		var seq []any
		for e.shiftRR() {
			itm, ok := e.dequeue()
			if !ok {
				t.Fatal("dequeue returned !ok")
			}
			seq = append(seq, itm.payload)
		}

		want := []any{"a0", "b0", "a1", "b1"}
		if len(seq) != len(want) {
			t.Fatalf("shifted %d items, want %d: %v", len(seq), len(want), seq)
		}
		for i := range want {
			if seq[i] != want[i] {
				t.Fatalf("shift order[%d] = %v, want %v (full: %v)", i, seq[i], want[i], seq)
			}
		}
	})

	t.Run("shift rr empty target", func(t *testing.T) {
		e := mkstage(t, mkconfig(qos.DummyPriorityEvaluator{}))
		cancelfn(t, e)
		defer cleanfn(t, e)

		e.subq[1] <- item{payload: "b"}

		if e.shiftRR() {
			t.Fatal("shiftRR on the empty target = true, want false")
		}
		if !e.shiftRR() {
			t.Fatal("shiftRR on the next non-empty target = false, want true")
		}
		if itm, ok := e.dequeue(); !ok || itm.payload != "b" {
			t.Fatalf("dequeue() = (%v, %v), want (b, true)", itm.payload, ok)
		}
	})

	t.Run("shift wrr", func(t *testing.T) {
		qc := qos.New(qos.RR, qos.DummyPriorityEvaluator{}).
			SetEgressCapacity(8).
			AddQueue(qos.Queue{Name: "a", Capacity: 100, Weight: 1}).
			AddQueue(qos.Queue{Name: "b", Capacity: 100, Weight: 2})

		e := mkstage(t, qc)
		cancelfn(t, e)
		defer cleanfn(t, e)

		for i := 0; i < 100; i++ {
			e.subq[0] <- item{payload: "a"}
			e.subq[1] <- item{payload: "b"}
		}

		for i := 0; i < 99; i++ {
			if !e.shiftWRR() {
				t.Fatalf("shiftWRR #%d = false, want true", i)
			}
			itm, ok := e.dequeue()
			if !ok {
				t.Fatalf("dequeue #%d returned !ok", i)
			}
			want := any("b")
			if e.eprior[i] == 0 {
				want = "a"
			}
			if itm.payload != want {
				t.Fatalf("shift #%d payload = %v, want %v (eprior[%d] = %d)",
					i, itm.payload, want, i, e.eprior[i])
			}
		}
	})

	t.Run("dequeue sq", func(t *testing.T) {
		cases := []struct {
			name string
			subq uint32
			want any
		}{
			{name: "first", subq: 0, want: "a"},
			{name: "second", subq: 1, want: "b"},
		}

		for _, c := range cases {
			t.Run(c.name, func(t *testing.T) {
				e := mkstage(t, mkconfig(qos.DummyPriorityEvaluator{}))
				cancelfn(t, e)
				defer cleanfn(t, e)

				e.subq[0] <- item{payload: "a"}
				e.subq[1] <- item{payload: "b"}
				if got := e.size(); got != 2 {
					t.Fatalf("size() = %d, want 2", got)
				}

				itm, ok := e.dequeueSQ(c.subq)
				if !ok || itm.payload != c.want {
					t.Fatalf("dequeueSQ(%d) = (%v, %v), want (%v, true)", c.subq, itm.payload, ok, c.want)
				}
				if got := e.size(); got != 1 {
					t.Fatalf("size() = %d, want 1", got)
				}
			})
		}
	})

	t.Run("dequeue egress", func(t *testing.T) {
		e := mkstage(t, mkconfig(qos.DummyPriorityEvaluator{}))
		cancelfn(t, e)

		e.subq[0] <- item{payload: "x"}
		if !e.shiftPQ() {
			t.Fatal("shiftPQ failed")
		}
		if got := e.size(); got != 1 {
			t.Fatalf("size() = %d, want 1 (item in egress)", got)
		}

		itm, ok := e.dequeue()
		if !ok || itm.payload != "x" {
			t.Fatalf("dequeue() = (%v, %v), want (x, true)", itm.payload, ok)
		}
		if got := e.size(); got != 0 {
			t.Fatalf("size() = %d, want 0", got)
		}

		if err := e.close(false); err != nil {
			t.Fatalf("close: %v", err)
		}
		if _, ok := e.dequeue(); ok {
			t.Fatal("dequeue from the closed queue = true, want false")
		}
	})

	t.Run("size", func(t *testing.T) {
		e := mkstage(t, mkconfig(qos.DummyPriorityEvaluator{}))
		cancelfn(t, e)
		defer cleanfn(t, e)

		e.subq[0] <- item{payload: "a"}
		e.subq[1] <- item{payload: "b"}
		if got := e.size(); got != 2 {
			t.Fatalf("size() = %d, want 2", got)
		}
		if got := e.size1(false); got != 2 {
			t.Fatalf("size1(false) = %d, want 2", got)
		}

		if !e.shiftPQ() {
			t.Fatal("shiftPQ failed")
		}
		if got := e.size(); got != 2 {
			t.Fatalf("size() = %d, want 2 (1 sub-queue + 1 egress)", got)
		}
		if got := e.size1(false); got != 1 {
			t.Fatalf("size1(false) = %d, want 1", got)
		}
	})

	t.Run("egress", func(t *testing.T) {
		cases := []struct {
			name      string
			streams   uint32
			wantNames []string
		}{
			{name: "single stream", streams: 1, wantNames: []string{"egress"}},
			{name: "multiple streams", streams: 3, wantNames: []string{"egress0", "egress1", "egress2"}},
		}

		for _, c := range cases {
			t.Run(c.name, func(t *testing.T) {
				eg := &egress{}
				if err := eg.init(&qos.EgressConfig{Capacity: 4, Streams: c.streams}); err != nil {
					t.Fatalf("egress init: %v", err)
				}
				if got := len(eg.pool); got != len(c.wantNames) {
					t.Fatalf("len(pool) = %d, want %d", got, len(c.wantNames))
				}
				if got := eg.size(); got != 0 {
					t.Fatalf("size() = %d, want 0", got)
				}

				for i := range c.wantNames {
					idx := eg.enqueue(item{payload: i})
					if idx != uint64(i) {
						t.Fatalf("enqueue #%d index = %d, want %d", i, idx, i)
					}
					if got := eg.qn(idx); got != c.wantNames[i] {
						t.Fatalf("qn(%d) = %q, want %q", idx, got, c.wantNames[i])
					}
				}
				if got := eg.size(); got != len(c.wantNames) {
					t.Fatalf("size() = %d, want %d", got, len(c.wantNames))
				}

				for i := range c.wantNames {
					itm, _, ok := eg.dequeue()
					if !ok || itm.payload != i {
						t.Fatalf("dequeue #%d = (%v, %v), want (%d, true)", i, itm.payload, ok, i)
					}
				}

				if err := eg.close(); err != nil {
					t.Fatalf("egress close: %v", err)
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
				e := mkstage(t, mkconfig(qos.DummyPriorityEvaluator{}))
				cancelfn(t, e)

				if err := e.close(c.force); err != nil {
					t.Fatalf("close(%v): %v", c.force, err)
				}
				if _, ok := e.dequeue(); ok {
					t.Fatal("dequeue from the closed queue = true, want false")
				}
				if got := atomic.LoadInt32(&e.ew); got != 0 {
					t.Fatalf("egress workers = %d, want 0", got)
				}
			})
		}
	})

	t.Run("queue integration", func(t *testing.T) {
		const n = 10

		w := &testWorker{}
		q, err := New(&Config{
			Workers: 1,
			Worker:  w,
			QoS: qos.New(qos.RR, qos.DummyPriorityEvaluator{}).
				SetEgressCapacity(16).
				AddQueue(qos.Queue{Name: "a", Capacity: 8, Weight: 1}).
				AddQueue(qos.Queue{Name: "b", Capacity: 8, Weight: 1}),
		})
		if err != nil {
			t.Fatal(err)
		}
		defer func() { _ = q.Close() }()

		for i := 0; i < n; i++ {
			if err := q.Enqueue(i); err != nil {
				t.Fatalf("enqueue #%d: %v", i, err)
			}
		}
		waitCond(t, func() bool { return w.processed() >= n })
		if got := w.processed(); got != n {
			t.Fatalf("processed = %d, want %d", got, n)
		}
	})
}
