package period

import (
	"cmp"
	"time"
)

// Interval is a signed calendar difference. Months and years overflow short
// months when added, as PHP DateInterval and Go time.AddDate do.
type Interval struct {
	Years, Months, Days     int
	Hours, Minutes, Seconds int
	Nanoseconds             int
}

func (v Interval) AddTo(t time.Time) time.Time {
	y, m, d := t.Date()
	h, min, s := t.Clock()
	return fields(t, y+v.Years, m+time.Month(v.Months), d+v.Days, h+v.Hours, min+v.Minutes, s+v.Seconds, t.Nanosecond()+v.Nanoseconds, true)
}

// Diff returns a signed calendar difference. For rounded day-or-coarser dates in
// the same location, clock changes at midnight do not shorten a calendar day.
func (p Precision) Diff(start, end time.Time) Interval {
	return p.diff(start, end, false)
}

func wallTime(t time.Time) time.Time {
	y, m, d := t.Date()
	h, min, s := t.Clock()
	return time.Date(y, m, d, h, min, s, t.Nanosecond(), time.UTC)
}

// Calendar normalization follows timelib's directional month borrowing and DST
// corrections. See THIRD_PARTY_NOTICES.md for the source and license.
func (p Precision) diff(start, end time.Time, absolute bool) Interval {
	sameZone := sameTimezone(start, end)
	if sameZone && p <= Day && start.Equal(p.Round(start)) && end.Equal(p.Round(end)) {
		h, min := start.Hour(), start.Minute()
		if end.Hour()*60+end.Minute() > h*60+min {
			h, min = end.Hour(), end.Minute()
		}
		start = fields(start, start.Year(), start.Month(), start.Day(), h, min, 0, 0, true)
		end = fields(end, end.Year(), end.Month(), end.Day(), h, min, 0, 0, true)
	}
	invert := start.After(end)
	if sameZone {
		invert = wallTime(start).After(wallTime(end))
	}
	if invert {
		start, end = end, start
	}
	_, startOffset := start.Zone()
	_, endOffset := end.Zone()
	offsetChange := endOffset - startOffset
	v := Interval{Years: end.Year() - start.Year(), Months: int(end.Month() - start.Month()), Days: end.Day() - start.Day(), Hours: end.Hour() - start.Hour(), Minutes: end.Minute() - start.Minute(), Seconds: end.Second() - start.Second(), Nanoseconds: end.Nanosecond() - start.Nanosecond()}
	if !sameZone {
		v.Seconds -= offsetChange
	}
	if sameZone && end.Before(start) {
		seconds := v.Minutes*60 + v.Seconds - offsetChange
		if seconds < 0 {
			seconds = -seconds
		}
		v.Hours, v.Minutes, v.Seconds = seconds/3600, seconds%3600/60, seconds%60
		invert = !invert
	}
	carry := func(value *int, base int, next *int) {
		quotient, remainder := *value/base, *value%base
		if remainder < 0 {
			quotient--
			remainder += base
		}
		*value = remainder
		*next += quotient
	}
	carry(&v.Nanoseconds, 1e9, &v.Seconds)
	carry(&v.Seconds, 60, &v.Minutes)
	carry(&v.Minutes, 60, &v.Hours)
	carry(&v.Hours, 24, &v.Days)
	carry(&v.Months, 12, &v.Years)
	base := end
	if invert {
		base = start
	}
	year, month := base.Year(), base.Month()
	for v.Days < 0 {
		if !invert {
			month--
		}
		v.Days += time.Date(year, month+1, 0, 12, 0, 0, 0, time.UTC).Day()
		v.Months--
		if invert {
			month++
		}
	}
	carry(&v.Months, 12, &v.Years)
	if sameZone {
		elapsed := end.Unix() - start.Unix()
		if start.IsDST() && !end.IsDST() && elapsed+int64(offsetChange) < 86400 {
			v.Hours -= offsetChange / 3600
			v.Minutes -= offsetChange % 3600 / 60
		} else if !start.IsDST() && end.IsDST() {
			transition, _ := end.ZoneBounds()
			oneDayLater := start.Unix() + 86400
			if !(oneDayLater > transition.Unix() && oneDayLater <= transition.Unix()+int64(offsetChange)) && (elapsed+int64(offsetChange))%86400 > end.Unix()-transition.Unix() {
				v.Hours -= offsetChange / 3600
				v.Minutes -= offsetChange % 3600 / 60
			}
		} else if elapsed >= 86400 {
			probe := end.Add(-time.Duration(endOffset) * time.Second)
			transition, _ := probe.ZoneBounds()
			_, offset := probe.Zone()
			correction := int64(startOffset - offset)
			if end.Unix() >= transition.Unix()-correction && end.Before(transition) {
				v.Days--
				v.Hours = 24
			}
		}
	}
	if invert && !absolute {
		v.Years, v.Months, v.Days, v.Hours, v.Minutes, v.Seconds, v.Nanoseconds = -v.Years, -v.Months, -v.Days, -v.Hours, -v.Minutes, -v.Seconds, -v.Nanoseconds
	}
	return v
}

// Duration measures the difference between included endpoints, without adding a
// precision unit. It is a calendar duration, not a time.Duration.
type Duration struct{ period Period }

func (p Period) Duration() Duration { return Duration{period: p} }

func (d Duration) Interval() Interval {
	p := d.period
	return p.precision.diff(p.IncludedEnd(), p.IncludedStart(), true)
}

// CompareAt orders calendar intervals after adding them to the same reference.
func (d Duration) CompareAt(other Duration, reference time.Time) int {
	return cmp.Compare(d.Interval().AddTo(reference).Unix(), other.Interval().AddTo(reference).Unix())
}

func (d Duration) CompareTo(other Duration) int {
	return d.CompareAt(other, time.Now().UTC().Truncate(time.Second))
}

// Equals retains PHP's shortcut for equal total day counts, even when sub-day
// durations differ. Use CompareAt for a consistent, deterministic ordering.
func (d Duration) Equals(other Duration) bool {
	a, b := d.period, other.period
	if a.start.Equal(b.start) && a.end.Equal(b.end) {
		return true
	}
	if a.IncludedStart().Equal(b.IncludedStart()) && a.IncludedEnd().Equal(b.IncludedEnd()) {
		return true
	}
	aRounded := a.precision <= Day && a.IncludedStart().Equal(a.precision.Round(a.IncludedStart())) && a.IncludedEnd().Equal(a.precision.Round(a.IncludedEnd()))
	bRounded := b.precision <= Day && b.IncludedStart().Equal(b.precision.Round(b.IncludedStart())) && b.IncludedEnd().Equal(b.precision.Round(b.IncludedEnd()))
	if dayCount(a.IncludedStart(), a.IncludedEnd(), aRounded) == dayCount(b.IncludedStart(), b.IncludedEnd(), bRounded) {
		return true
	}
	return d.CompareTo(other) == 0
}

func (d Duration) IsLargerThan(other Duration) bool  { return d.CompareTo(other) > 0 }
func (d Duration) IsSmallerThan(other Duration) bool { return d.CompareTo(other) < 0 }
