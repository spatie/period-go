package period

import "time"

// Precision is the smallest unit used to round, iterate and compare dates.
type Precision uint8

const (
	Year Precision = iota
	Month
	Day
	Hour
	Minute
	Second
)

func (p Precision) valid() bool { return p <= Second }

// Layout returns a Go time layout with exactly this precision.
func (p Precision) Layout() string {
	if !p.valid() {
		return ""
	}
	return [...]string{"2006", "2006-01", "2006-01-02", "2006-01-02 15", "2006-01-02 15:04", "2006-01-02 15:04:05"}[p]
}

func (p Precision) String() string {
	if !p.valid() {
		return "invalid"
	}
	return [...]string{"year", "month", "day", "hour", "minute", "second"}[p]
}

// HigherThan reports whether p is finer than other.
func (p Precision) HigherThan(other Precision) bool { return p > other }

// Round rounds down in the date's location, preserving a repeated hour's offset.
func (p Precision) Round(t time.Time) time.Time {
	y, m, d := t.Date()
	h, min, s := t.Clock()
	if p < Month {
		m = 1
	}
	if p < Day {
		d = 1
	}
	if p < Hour {
		h = 0
	}
	if p < Minute {
		min = 0
	}
	if p < Second {
		s = 0
	}
	return fields(t, y, m, d, h, min, s, 0, p >= Hour)
}

// Ceiling returns the last second in the date's precision unit.
func (p Precision) Ceiling(t time.Time) time.Time {
	y, m, d := t.Date()
	h, min, s := t.Clock()
	if p < Month {
		m = 12
	}
	if p < Day {
		d = time.Date(y, m+1, 0, 12, 0, 0, 0, time.UTC).Day()
	}
	if p < Hour {
		h = 23
	}
	if p < Minute {
		min = 59
	}
	if p < Second {
		s = 59
	}
	return fields(t, y, m, d, h, min, s, 0, p >= Hour)
}

// Increment adds one precision unit and rounds down.
func (p Precision) Increment(t time.Time) time.Time { return p.Round(p.shift(t, 1)) }

// Decrement subtracts one precision unit and rounds down.
func (p Precision) Decrement(t time.Time) time.Time { return p.Round(p.shift(t, -1)) }

func (p Precision) shift(t time.Time, n int) time.Time {
	switch p {
	case Hour:
		return t.Add(time.Duration(n) * time.Hour)
	case Minute:
		return t.Add(time.Duration(n) * time.Minute)
	case Second:
		return t.Add(time.Duration(n) * time.Second)
	}
	y, m, d := t.Date()
	switch p {
	case Year:
		y += n
	case Month:
		m += time.Month(n)
	case Day:
		d += n
	}
	h, min, s := t.Clock()
	return fields(t, y, m, d, h, min, s, t.Nanosecond(), true)
}

// fields resolves gaps forwards, unlike time.Date's unspecified choice at a
// transition. For a fold, an existing offset is retained only when requested.
func fields(original time.Time, y int, m time.Month, d, h, min, s, ns int, keepOffset bool) time.Time {
	wall := time.Date(y, m, d, h, min, s, ns, time.UTC)
	loc := original.Location()
	guess := time.Date(y, m, d, h, min, s, ns, loc)
	_, oldOffset := original.Zone()
	offsets := map[int]bool{oldOffset: true}
	for _, probe := range []time.Time{guess.Add(-48 * time.Hour), guess, guess.Add(48 * time.Hour)} {
		_, offset := probe.Zone()
		offsets[offset] = true
	}
	var chosen, forward time.Time
	for offset := range offsets {
		candidate := wall.Add(-time.Duration(offset) * time.Second).In(loc)
		cy, cm, cd := candidate.Date()
		ch, cmin, cs := candidate.Clock()
		local := time.Date(cy, cm, cd, ch, cmin, cs, candidate.Nanosecond(), time.UTC)
		if local.Equal(wall) {
			if keepOffset && offset == oldOffset {
				return candidate
			}
			if chosen.IsZero() || candidate.Before(chosen) {
				chosen = candidate
			}
		} else if local.After(wall) && (forward.IsZero() || candidate.Before(forward)) {
			forward = candidate
		}
	}
	if !chosen.IsZero() {
		return chosen
	}
	if !forward.IsZero() {
		return forward
	}
	return guess
}

func sameTimezone(a, b time.Time) bool {
	if a.Location().String() != b.Location().String() {
		return false
	}
	if a.Location().String() != "" {
		return true
	}
	_, left := a.Zone()
	_, right := b.Zone()
	return left == right
}

// Boundaries determines which endpoints a period excludes.
type Boundaries uint8

const (
	ExcludeNone  Boundaries = 0
	ExcludeStart Boundaries = 1
	ExcludeEnd   Boundaries = 2
	ExcludeAll   Boundaries = 3
)

func (b Boundaries) StartIncluded() bool { return b&ExcludeStart == 0 }
func (b Boundaries) EndIncluded() bool   { return b&ExcludeEnd == 0 }
func (b Boundaries) StartExcluded() bool { return !b.StartIncluded() }
func (b Boundaries) EndExcluded() bool   { return !b.EndIncluded() }
