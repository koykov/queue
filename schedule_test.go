package queue

import (
	"testing"
	"time"
)

func TestSchedule(t *testing.T) {
	t.Run("min > max", func(t *testing.T) {
		s := NewSchedule()
		if err := s.AddRange("foobar", ScheduleParams{10, 8, 0, 0}); err != ErrSchedMinGtMax {
			t.Errorf("bad error: need %s, got %s", ErrSchedMinGtMax, err)
		}
	})
	t.Run("bad range", func(t *testing.T) {
		s := NewSchedule()
		if err := s.AddRange("foobar", ScheduleParams{0, 1, 0, 0}); err != ErrSchedBadRange {
			t.Errorf("bad error: need %s, got %s", ErrSchedBadRange, err)
		}
	})
	t.Run("bad range -20:00:00", func(t *testing.T) {
		s := NewSchedule()
		if err := s.AddRange("-20:00:00", ScheduleParams{0, 1, 0, 0}); err != ErrSchedBadRange {
			t.Errorf("bad error: need %s, got %s", ErrSchedBadRange, err)
		}
	})
	t.Run("bad range 06:00:00-", func(t *testing.T) {
		s := NewSchedule()
		if err := s.AddRange("06:00:00-", ScheduleParams{0, 1, 0, 0}); err != ErrSchedBadRange {
			t.Errorf("bad error: need %s, got %s", ErrSchedBadRange, err)
		}
	})
	t.Run("08:30:00-14:00:05", func(t *testing.T) {
		exp := `[
	08:30:00.000-14:00:05.000 min: 0 max: 1 wakeup: 0.5 sleep: 0.1
]`
		rules := []string{
			"08:30-14:00:05",
			"08:30:00.000-14:00:05",
			"08:30:00-14:00:05.000",
		}
		for _, r := range rules {
			s := NewSchedule()
			if err := s.AddRange(r, ScheduleParams{0, 1, .5, .1}); err != nil {
				t.Error(err)
			}
			if s.String() != exp {
				t.Error("schedule failed")
			}
		}
	})
	t.Run("sort", func(t *testing.T) {
		exp := `[
	06:12:43.000-08:43:12.000 min: 0 max: 1 wakeup: 0 sleep: 0
	12:00:00.000-13:00:00.000 min: 0 max: 1 wakeup: 0 sleep: 0,
	16:00:30.000-18:05:32.000 min: 0 max: 1 wakeup: 0 sleep: 0,
]`
		s := NewSchedule()
		_ = s.AddRange("12:00-13:00", ScheduleParams{0, 1, 0, 0})
		_ = s.AddRange("06:12:43-08:43:12", ScheduleParams{0, 1, 0, 0})
		_ = s.AddRange("16:00:30-18:05:32", ScheduleParams{0, 1, 0, 0})
		if s.String() != exp {
			t.Error("sort failed")
		}
	})
}

type schedRange struct {
	raw    string
	params ScheduleParams
}

var (
	schedParamsA = ScheduleParams{1, 4, .5, .1}
	schedParamsB = ScheduleParams{2, 8, .25, .05}
)

func mktime(h, m, s, msec int) time.Time {
	return time.Date(2026, 1, 2, h, m, s, msec*int(time.Millisecond), time.UTC)
}

func addSchedRanges(t *testing.T, s *Schedule, ranges []schedRange) {
	t.Helper()
	for _, r := range ranges {
		if err := s.AddRange(r.raw, r.params); err != nil {
			t.Fatalf("AddRange(%q): %v", r.raw, err)
		}
	}
}

func TestScheduleAddRange(t *testing.T) {
	cases := []struct {
		name    string
		raw     string
		params  ScheduleParams
		wantErr error
	}{
		{
			name:   "valid hh:mm",
			raw:    "12:00-13:00",
			params: schedParamsA,
		},
		{
			name:   "valid hh:mm:ss",
			raw:    "12:00:30-13:00:45",
			params: schedParamsA,
		},
		{
			name:   "valid hh:mm:ss.msc",
			raw:    "12:00:30.123-13:00:45.987",
			params: schedParamsA,
		},
		{
			name:   "left wildcard",
			raw:    "*-12:00",
			params: schedParamsA,
		},
		{
			name:   "right wildcard",
			raw:    "06:00-*",
			params: schedParamsA,
		},
		{
			name:   "both wildcards",
			raw:    "*-*",
			params: schedParamsA,
		},
		{
			name:   "equal bounds",
			raw:    "12:00-12:00",
			params: schedParamsA,
		},
		{
			// The fourth millisecond digit is ignored by the regexp.
			name:   "four digit millisecond",
			raw:    "12:00:00.1234-13:00:00",
			params: schedParamsA,
		},
		{
			name:    "no separator",
			raw:     "foobar",
			params:  ScheduleParams{0, 1, 0, 0},
			wantErr: ErrSchedBadRange,
		},
		{
			name:    "dash only",
			raw:     "-",
			params:  ScheduleParams{0, 1, 0, 0},
			wantErr: ErrSchedBadRange,
		},
		{
			name:    "empty left",
			raw:     "-12:00",
			params:  ScheduleParams{0, 1, 0, 0},
			wantErr: ErrSchedBadRange,
		},
		{
			name:    "empty right",
			raw:     "12:00-",
			params:  ScheduleParams{0, 1, 0, 0},
			wantErr: ErrSchedBadRange,
		},
		{
			name:    "zero max workers",
			raw:     "12:00-13:00",
			params:  ScheduleParams{0, 0, 0, 0},
			wantErr: ErrSchedZeroMax,
		},
		{
			name:    "min greater than max",
			raw:     "12:00-13:00",
			params:  ScheduleParams{10, 8, 0, 0},
			wantErr: ErrSchedMinGtMax,
		},
		{
			name:    "right before left",
			raw:     "14:00-08:30",
			params:  ScheduleParams{0, 1, 0, 0},
			wantErr: ErrSchedBadRange,
		},
		{
			name:    "bad time",
			raw:     "aa:bb-12:00",
			params:  ScheduleParams{0, 1, 0, 0},
			wantErr: ErrSchedBadTime,
		},
		{
			name:    "bad hour",
			raw:     "24:00-25:00",
			params:  ScheduleParams{0, 1, 0, 0},
			wantErr: ErrSchedBadHour,
		},
		{
			name:    "bad minute",
			raw:     "12:60-13:00",
			params:  ScheduleParams{0, 1, 0, 0},
			wantErr: ErrSchedBadMin,
		},
		{
			name:    "bad second",
			raw:     "12:00:60-13:00",
			params:  ScheduleParams{0, 1, 0, 0},
			wantErr: ErrSchedBadSec,
		},
		{
			name:    "bad right time",
			raw:     "12:00-25:00",
			params:  ScheduleParams{0, 1, 0, 0},
			wantErr: ErrSchedBadHour,
		},
	}

	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			s := NewSchedule()
			err := s.AddRange(c.raw, c.params)
			if err != c.wantErr {
				t.Fatalf("AddRange(%q) error = %v, want %v", c.raw, err, c.wantErr)
			}
			if c.wantErr == nil && s.Len() != 1 {
				t.Fatalf("AddRange(%q) added %d ranges, want 1", c.raw, s.Len())
			}
			if c.wantErr != nil && s.Len() != 0 {
				t.Fatalf("AddRange(%q) added %d ranges on error, want 0", c.raw, s.Len())
			}
		})
	}
}

func TestScheduleParse(t *testing.T) {
	cases := []struct {
		name    string
		raw     string
		target  int
		want    uint32
		wantErr error
	}{
		{
			name:   "midnight",
			raw:    "00:00",
			target: 0,
			want:   0,
		},
		{
			name:   "end of day",
			raw:    "23:59",
			target: 0,
			want:   23*msHour + 59*msMin,
		},
		{
			name:   "with seconds",
			raw:    "12:34:56",
			target: 0,
			want:   12*msHour + 34*msMin + 56*msSec,
		},
		{
			name:   "with milliseconds",
			raw:    "12:34:56.789",
			target: 0,
			want:   12*msHour + 34*msMin + 56*msSec + 789*msItself,
		},
		{
			name:   "wildcard start",
			raw:    "*",
			target: 0,
			want:   0,
		},
		{
			name:   "wildcard end",
			raw:    "*",
			target: 1,
			want:   23*msHour + 59*msMin + 59*msSec + 999*msItself,
		},
		{
			name:    "single digit hour",
			raw:     "1:00",
			target:  0,
			wantErr: ErrSchedBadTime,
		},
		{
			name:    "bad hour",
			raw:     "24:00",
			target:  0,
			wantErr: ErrSchedBadHour,
		},
		{
			name:    "bad minute",
			raw:     "12:60",
			target:  0,
			wantErr: ErrSchedBadMin,
		},
		{
			name:    "bad second",
			raw:     "12:00:60",
			target:  0,
			wantErr: ErrSchedBadSec,
		},
		{
			// The regexp captures exactly three millisecond digits.
			name:   "extra millisecond digit",
			raw:    "12:00:00.1000",
			target: 0,
			want:   12*msHour + 100*msItself,
		},
		{
			name:   "trailing garbage",
			raw:    "12:00xyz",
			target: 0,
			want:   12 * msHour,
		},
	}

	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			s := NewSchedule()
			got, err := s.parse(c.raw, c.target)
			if err != c.wantErr {
				t.Fatalf("parse(%q, %d) error = %v, want %v", c.raw, c.target, err, c.wantErr)
			}
			if err == nil && got != c.want {
				t.Fatalf("parse(%q, %d) = %d, want %d", c.raw, c.target, got, c.want)
			}
		})
	}
}

func TestScheduleGet(t *testing.T) {
	cases := []struct {
		name   string
		ranges []schedRange
		now    time.Time
		wantID int
		want   ScheduleParams
	}{
		{
			name:   "empty",
			now:    mktime(12, 0, 0, 0),
			wantID: -1,
			want:   ScheduleParams{},
		},
		{
			name:   "inside",
			ranges: []schedRange{{"12:00-13:00", schedParamsA}},
			now:    mktime(12, 30, 0, 0),
			wantID: 0,
			want:   schedParamsA,
		},
		{
			name:   "left boundary is inclusive",
			ranges: []schedRange{{"12:00-13:00", schedParamsA}},
			now:    mktime(12, 0, 0, 0),
			wantID: 0,
			want:   schedParamsA,
		},
		{
			name:   "right boundary is exclusive",
			ranges: []schedRange{{"12:00-13:00", schedParamsA}},
			now:    mktime(13, 0, 0, 0),
			wantID: -1,
			want:   ScheduleParams{},
		},
		{
			name:   "last millisecond before the right boundary",
			ranges: []schedRange{{"12:00-13:00", schedParamsA}},
			now:    mktime(12, 59, 59, 999),
			wantID: 0,
			want:   schedParamsA,
		},
		{
			name:   "before the first range",
			ranges: []schedRange{{"12:00-13:00", schedParamsA}},
			now:    mktime(11, 59, 59, 999),
			wantID: -1,
			want:   ScheduleParams{},
		},
		{
			name:   "after the last range",
			ranges: []schedRange{{"12:00-13:00", schedParamsA}},
			now:    mktime(23, 59, 59, 999),
			wantID: -1,
			want:   ScheduleParams{},
		},
		{
			name:   "second range",
			ranges: []schedRange{{"06:00-08:00", schedParamsA}, {"12:00-13:00", schedParamsB}},
			now:    mktime(12, 30, 0, 0),
			wantID: 1,
			want:   schedParamsB,
		},
		{
			name:   "unsorted insertion first",
			ranges: []schedRange{{"16:00-18:00", schedParamsA}, {"06:00-08:00", schedParamsB}},
			now:    mktime(7, 0, 0, 0),
			wantID: 0,
			want:   schedParamsB,
		},
		{
			name:   "unsorted insertion second",
			ranges: []schedRange{{"16:00-18:00", schedParamsA}, {"06:00-08:00", schedParamsB}},
			now:    mktime(17, 0, 0, 0),
			wantID: 1,
			want:   schedParamsA,
		},
		{
			name:   "overlapping ranges take the first one",
			ranges: []schedRange{{"08:00-12:00", schedParamsA}, {"10:00-14:00", schedParamsB}},
			now:    mktime(11, 0, 0, 0),
			wantID: 0,
			want:   schedParamsA,
		},
		{
			name:   "sub-second range hit",
			ranges: []schedRange{{"12:00:00.100-12:00:00.200", schedParamsA}},
			now:    mktime(12, 0, 0, 150),
			wantID: 0,
			want:   schedParamsA,
		},
		{
			name:   "sub-second range miss below",
			ranges: []schedRange{{"12:00:00.100-12:00:00.200", schedParamsA}},
			now:    mktime(12, 0, 0, 99),
			wantID: -1,
			want:   ScheduleParams{},
		},
		{
			name:   "sub-second range miss at the right boundary",
			ranges: []schedRange{{"12:00:00.100-12:00:00.200", schedParamsA}},
			now:    mktime(12, 0, 0, 200),
			wantID: -1,
			want:   ScheduleParams{},
		},
		{
			name:   "right wildcard",
			ranges: []schedRange{{"06:00-*", schedParamsA}},
			now:    mktime(23, 30, 0, 0),
			wantID: 0,
			want:   schedParamsA,
		},
		{
			name:   "left wildcard",
			ranges: []schedRange{{"*-06:00", schedParamsA}},
			now:    mktime(5, 0, 0, 0),
			wantID: 0,
			want:   schedParamsA,
		},
	}

	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			s := NewSchedule()
			addSchedRanges(t, s, c.ranges)
			got, id := s.get(c.now)
			if id != c.wantID {
				t.Fatalf("schedID = %d, want %d", id, c.wantID)
			}
			if got != c.want {
				t.Fatalf("params = %+v, want %+v", got, c.want)
			}
		})
	}
}

// TestScheduleGetNow is a smoke test for the public Get wrapper: the time
// dependent logic itself is covered by TestScheduleGet via get.
func TestScheduleGetNow(t *testing.T) {
	cases := []struct {
		name   string
		ranges []schedRange
		wantID int
		want   ScheduleParams
	}{
		{
			name:   "empty",
			wantID: -1,
			want:   ScheduleParams{},
		},
		{
			// The whole day is covered, so the hit does not depend on the
			// moment the test runs.
			name:   "full day",
			ranges: []schedRange{{"*-*", schedParamsA}},
			wantID: 0,
			want:   schedParamsA,
		},
	}

	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			s := NewSchedule()
			addSchedRanges(t, s, c.ranges)
			got, id := s.Get()
			if id != c.wantID {
				t.Fatalf("schedID = %d, want %d", id, c.wantID)
			}
			if got != c.want {
				t.Fatalf("params = %+v, want %+v", got, c.want)
			}
		})
	}
}

func TestScheduleWorkersMaxDaily(t *testing.T) {
	cases := []struct {
		name   string
		ranges []schedRange
		want   uint32
	}{
		{
			name: "empty",
			want: 0,
		},
		{
			name:   "single range",
			ranges: []schedRange{{"12:00-13:00", ScheduleParams{1, 4, 0, 0}}},
			want:   4,
		},
		{
			name: "maximum over ranges",
			ranges: []schedRange{
				{"01:00-02:00", ScheduleParams{1, 2, 0, 0}},
				{"03:00-04:00", ScheduleParams{2, 8, 0, 0}},
				{"05:00-06:00", ScheduleParams{1, 4, 0, 0}},
			},
			want: 8,
		},
	}

	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			s := NewSchedule()
			addSchedRanges(t, s, c.ranges)
			if got := s.WorkersMaxDaily(); got != c.want {
				t.Fatalf("WorkersMaxDaily() = %d, want %d", got, c.want)
			}
		})
	}
}

func TestScheduleCopy(t *testing.T) {
	cases := []struct {
		name      string
		ranges    []schedRange
		added     []schedRange
		probe     time.Time
		wantOrig  ScheduleParams
		wantCopy  ScheduleParams
		wantID    int
		wantIDCpy int
	}{
		{
			name:      "empty original",
			added:     []schedRange{{"12:00-13:00", schedParamsA}},
			probe:     mktime(12, 30, 0, 0),
			wantOrig:  ScheduleParams{},
			wantCopy:  schedParamsA,
			wantID:    -1,
			wantIDCpy: 0,
		},
		{
			name:      "independent ranges",
			ranges:    []schedRange{{"12:00-13:00", schedParamsA}},
			added:     []schedRange{{"14:00-15:00", schedParamsB}},
			probe:     mktime(14, 30, 0, 0),
			wantOrig:  ScheduleParams{},
			wantCopy:  schedParamsB,
			wantID:    -1,
			wantIDCpy: 1,
		},
		{
			name:      "no additions",
			ranges:    []schedRange{{"12:00-13:00", schedParamsA}},
			probe:     mktime(12, 30, 0, 0),
			wantOrig:  schedParamsA,
			wantCopy:  schedParamsA,
			wantID:    0,
			wantIDCpy: 0,
		},
	}

	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			s := NewSchedule()
			addSchedRanges(t, s, c.ranges)
			cpy := s.Copy()
			addSchedRanges(t, cpy, c.added)

			if got, want := s.Len(), len(c.ranges); got != want {
				t.Fatalf("original len = %d, want %d", got, want)
			}
			if got, want := cpy.Len(), len(c.ranges)+len(c.added); got != want {
				t.Fatalf("copy len = %d, want %d", got, want)
			}

			gotOrig, idOrig := s.get(c.probe)
			if idOrig != c.wantID || gotOrig != c.wantOrig {
				t.Fatalf("original get = (%+v, %d), want (%+v, %d)", gotOrig, idOrig, c.wantOrig, c.wantID)
			}
			gotCopy, idCopy := cpy.get(c.probe)
			if idCopy != c.wantIDCpy || gotCopy != c.wantCopy {
				t.Fatalf("copy get = (%+v, %d), want (%+v, %d)", gotCopy, idCopy, c.wantCopy, c.wantIDCpy)
			}
		})
	}
}

func TestQueueEmptySchedule(t *testing.T) {
	q, err := New(&Config{
		Capacity:   4,
		WorkersMin: 1,
		WorkersMax: 2,
		Worker:     &testWorker{},
		Schedule:   NewSchedule(),
	})
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = q.Close() }()

	if got := q.getWorkersUp(); got != 1 {
		t.Fatalf("workersUp = %d, want 1", got)
	}
	if q.schedID != -1 {
		t.Fatalf("schedID = %d, want -1", q.schedID)
	}
}

func TestScheduleSort(t *testing.T) {
	cases := []struct {
		name   string
		ranges []schedRange
	}{
		{
			name: "empty",
		},
		{
			name:   "single",
			ranges: []schedRange{{"12:00-13:00", schedParamsA}},
		},
		{
			name: "unsorted",
			ranges: []schedRange{
				{"16:00-18:00", schedParamsA},
				{"06:00-08:00", schedParamsB},
				{"12:00-13:00", schedParamsA},
			},
		},
	}

	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			s := NewSchedule()
			addSchedRanges(t, s, c.ranges)

			first := s.String()
			for i := 0; i < 3; i++ {
				if got := s.String(); got != first {
					t.Fatalf("String() changed after repeated sorting:\n%s\n---\n%s", first, got)
				}
			}
		})
	}
}
