// Package period compares immutable date ranges at an explicit calendar precision.
package period

import (
	"errors"
	"fmt"
	"iter"
	"strings"
	"time"
)

var (
	ErrInvalidPeriod     = errors.New("period: invalid period")
	ErrPrecisionMismatch = errors.New("period: precisions do not match")
	ErrInvalidPrecision  = errors.New("period: invalid precision")
	ErrInvalidBoundaries = errors.New("period: invalid boundaries")
	ErrCeilingPrecision  = errors.New("period: ceiling precision is finer than period precision")
)

// Period is immutable. Its zero value is a single year starting at time.Time{}.
// Dates and operations are safe for concurrent use if a custom iterator is too.
type Period struct {
	start, end time.Time
	precision  Precision
	boundaries Boundaries
	iterator   func(Period) iter.Seq[time.Time]
}

// Option configures period construction.
type Option func(*Period)

func WithPrecision(p Precision) Option   { return func(v *Period) { v.precision = p } }
func WithBoundaries(b Boundaries) Option { return func(v *Period) { v.boundaries = b } }

// WithIterator replaces date iteration, including month and year Length.
// Derived periods retain the callback. Use CalendarDates inside it to avoid recursion.
func WithIterator(dates func(Period) iter.Seq[time.Time]) Option {
	return func(v *Period) { v.iterator = dates }
}

// New rounds the input dates to day precision unless configured otherwise.
func New(start, end time.Time, options ...Option) (Period, error) {
	p := Period{start: start, end: end, precision: Day}
	for _, option := range options {
		option(&p)
	}
	if !p.precision.valid() {
		return Period{}, ErrInvalidPrecision
	}
	p.start, p.end = p.precision.Round(start), p.precision.Round(end)
	if err := p.validate(); err != nil {
		return Period{}, err
	}
	return p, nil
}

// NewExact preserves unrounded dates, as PHP's direct constructor does.
func NewExact(start, end time.Time, precision Precision, boundaries Boundaries) (Period, error) {
	p := Period{start: start, end: end, precision: precision, boundaries: boundaries}
	return p, p.validate()
}

func (p Period) validate() error {
	if !p.precision.valid() {
		return ErrInvalidPrecision
	}
	if p.boundaries > ExcludeAll {
		return ErrInvalidBoundaries
	}
	if p.start.After(p.end) {
		return fmt.Errorf("%w: end precedes start", ErrInvalidPeriod)
	}
	return nil
}

// Parse accepts ISO dates, local date-times or RFC3339 timestamps. Dates without
// an offset use UTC, never the process's local timezone.
func Parse(start, end string, options ...Option) (Period, error) {
	a, err := parseDate(start)
	if err != nil {
		return Period{}, err
	}
	b, err := parseDate(end)
	if err != nil {
		return Period{}, err
	}
	return New(a, b, options...)
}

func parseDate(s string) (time.Time, error) {
	for _, layout := range []string{time.RFC3339Nano, Second.Layout(), Minute.Layout(), Hour.Layout(), Day.Layout(), Month.Layout(), Year.Layout()} {
		if t, err := time.Parse(layout, s); err == nil {
			return t, nil
		}
	}
	return time.Time{}, fmt.Errorf("%w: cannot parse date %q", ErrInvalidPeriod, s)
}

// ParseInLocation uses a Go layout and an explicit location for both input dates.
func ParseInLocation(layout, start, end string, location *time.Location, options ...Option) (Period, error) {
	a, err := time.ParseInLocation(layout, start, location)
	if err != nil {
		return Period{}, fmt.Errorf("%w: %w", ErrInvalidPeriod, err)
	}
	b, err := time.ParseInLocation(layout, end, location)
	if err != nil {
		return Period{}, fmt.Errorf("%w: %w", ErrInvalidPeriod, err)
	}
	return New(a, b, options...)
}

// FromString reads the bracket notation returned by String, inferring precision.
// Bracket notation has no timezone, so parsed dates use UTC.
func FromString(s string) (Period, error) {
	s = strings.TrimSpace(s)
	if len(s) < 3 {
		return Period{}, ErrInvalidPeriod
	}
	b := ExcludeNone
	switch s[0] {
	case '[':
	case '(':
		b |= ExcludeStart
	default:
		return Period{}, ErrInvalidPeriod
	}
	switch s[len(s)-1] {
	case ']':
	case ')':
		b |= ExcludeEnd
	default:
		return Period{}, ErrInvalidPeriod
	}
	parts := strings.Split(s[1:len(s)-1], ",")
	if len(parts) != 2 {
		return Period{}, ErrInvalidPeriod
	}
	a, z := strings.TrimSpace(parts[0]), strings.TrimSpace(parts[1])
	for p := Year; p <= Second; p++ {
		if len(a) == len(p.Layout()) && len(z) == len(p.Layout()) {
			return ParseInLocation(p.Layout(), a, z, time.UTC, WithPrecision(p), WithBoundaries(b))
		}
	}
	return Period{}, ErrInvalidPeriod
}

func (p Period) Start() time.Time       { return p.start }
func (p Period) End() time.Time         { return p.end }
func (p Period) Precision() Precision   { return p.precision }
func (p Period) Boundaries() Boundaries { return p.boundaries }
func (p Period) IsStartIncluded() bool  { return p.boundaries.StartIncluded() }
func (p Period) IsEndIncluded() bool    { return p.boundaries.EndIncluded() }
func (p Period) IsStartExcluded() bool  { return !p.IsStartIncluded() }
func (p Period) IsEndExcluded() bool    { return !p.IsEndIncluded() }

func (p Period) IncludedStart() time.Time {
	if p.IsStartIncluded() {
		return p.start
	}
	if p.precision <= Day && p.start.Equal(p.precision.Round(p.start)) {
		return p.precision.Increment(p.start)
	}
	return p.precision.shift(p.start, 1)
}

func (p Period) IncludedEnd() time.Time {
	if p.IsEndIncluded() {
		return p.end
	}
	if p.precision <= Day && p.end.Equal(p.precision.Round(p.end)) {
		return p.precision.Decrement(p.end)
	}
	return p.precision.shift(p.end, -1)
}

// CeilingEnd returns the last second of the included end's precision unit.
// An optional precision may be coarser, but never finer, than the period's.
func (p Period) CeilingEnd(precision ...Precision) (time.Time, error) {
	unit := p.precision
	if len(precision) > 1 {
		return time.Time{}, ErrInvalidPrecision
	}
	if len(precision) == 1 {
		unit = precision[0]
	}
	if !unit.valid() {
		return time.Time{}, ErrInvalidPrecision
	}
	if unit > p.precision {
		return time.Time{}, ErrCeilingPrecision
	}
	return unit.Ceiling(p.IncludedEnd()), nil
}

func (p Period) String() string {
	a, b := "[", "]"
	if p.IsStartExcluded() {
		a = "("
	}
	if p.IsEndExcluded() {
		b = ")"
	}
	return a + p.start.Format(p.precision.Layout()) + "," + p.end.Format(p.precision.Layout()) + b
}

// CalendarDates lazily iterates calendar units, independently of WithIterator.
// Like PHP DatePeriod, it includes dates strictly before includedEnd + one second.
func (p Period) CalendarDates() iter.Seq[time.Time] {
	return func(yield func(time.Time) bool) {
		end := p.IncludedEnd().Add(time.Second)
		for t := p.IncludedStart(); t.Before(end); {
			if !yield(t) {
				return
			}
			next := p.precision.shift(t, 1)
			if p.precision >= Hour {
				y, m, d := t.Date()
				h, min, s := t.Clock()
				switch p.precision {
				case Hour:
					h++
				case Minute:
					min++
				case Second:
					s++
				}
				next = fields(t, y, m, d, h, min, s, t.Nanosecond(), true)
			}
			if !next.After(t) {
				return
			}
			t = next
		}
	}
}

func (p Period) Dates() iter.Seq[time.Time] {
	if p.iterator != nil {
		return p.iterator(p)
	}
	return p.CalendarDates()
}

// Length includes both included endpoints. Day lengths use calendar days,
// sub-day lengths use elapsed seconds, and month/year lengths use Dates.
func (p Period) Length() int64 {
	if p.precision <= Month {
		var n int64
		for range p.Dates() {
			n++
		}
		return n
	}
	a, b := p.IncludedStart(), p.IncludedEnd()
	if a.After(b) && !a.Before(b.Add(time.Second)) {
		return 0
	}
	seconds := b.Unix() - a.Unix()
	if seconds < 0 {
		seconds = -seconds
	}
	switch p.precision {
	case Second:
		return seconds + 1
	case Minute:
		return seconds/60 + 1
	case Hour:
		return seconds/3600 + 1
	default:
		return dayCount(a, b, a.Equal(p.precision.Round(a)) && b.Equal(p.precision.Round(b))) + 1
	}
}

func dayCount(a, b time.Time, rounded bool) int64 {
	if a.After(b) {
		a, b = b, a
	}
	if !sameTimezone(a, b) {
		return (b.Unix() - a.Unix()) / 86400
	}
	y, m, d := a.Date()
	u, v, w := b.Date()
	days := (time.Date(u, v, w, 0, 0, 0, 0, time.UTC).Unix() - time.Date(y, m, d, 0, 0, 0, 0, time.UTC).Unix()) / 86400
	if !rounded {
		h, min, s := a.Clock()
		hh, mm, ss := b.Clock()
		if hh*3600+mm*60+ss < h*3600+min*60+s || (hh*3600+mm*60+ss == h*3600+min*60+s && b.Nanosecond() < a.Nanosecond()) {
			days--
		}
	}
	return max(0, days)
}
