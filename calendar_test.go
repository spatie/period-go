package period_test

import (
	"reflect"
	"slices"
	"testing"
	"time"

	"github.com/spatie/period-go"
)

func zone(t *testing.T, name string) *time.Location {
	t.Helper()
	loc, err := time.LoadLocation(name)
	if err != nil {
		t.Fatal(err)
	}
	return loc
}

func TestMidnightChanges(t *testing.T) {
	for _, tc := range []struct{ location, day string }{
		{"America/Havana", "2020-03-08"}, {"Asia/Beirut", "2020-03-29"},
		{"America/Santiago", "2020-09-06"}, {"Atlantic/Azores", "2020-03-29"},
		{"Asia/Tehran", "2022-03-22"}, {"America/Sao_Paulo", "2018-11-04"},
		{"America/Asuncion", "2020-10-04"}, {"Asia/Gaza", "2020-03-28"},
		{"Asia/Amman", "2020-03-27"}, {"America/Havana", "2020-11-01"},
		{"Atlantic/Azores", "2020-10-25"}, {"Asia/Gaza", "2020-10-24"}, {"Asia/Amman", "2020-10-30"},
	} {
		t.Run(tc.location+tc.day, func(t *testing.T) {
			noon, err := time.ParseInLocation(time.DateTime, tc.day+" 12:00:00", zone(t, tc.location))
			if err != nil {
				t.Fatal(err)
			}
			makePeriod := func(a, b int, boundaries period.Boundaries) period.Period {
				p, e := period.New(noon.AddDate(0, 0, a), noon.AddDate(0, 0, b), period.WithBoundaries(boundaries))
				if e != nil {
					t.Fatal(e)
				}
				return p
			}
			for _, offset := range [][2]int{{0, 0}, {0, 3}, {-1, 0}, {-3, 3}} {
				p := makePeriod(offset[0], offset[1], period.ExcludeNone)
				if p.Length() != int64(offset[1]-offset[0]+1) {
					t.Fatal(p, p.Length())
				}
			}
			a := makePeriod(-1, 1, period.ExcludeAll)
			if a.Length() != 1 || a.IncludedStart().Format(time.DateOnly) != tc.day || a.IncludedEnd().Format(time.DateOnly) != tc.day {
				t.Fatal(a, a.IncludedStart(), a.IncludedEnd())
			}
			whole, day := makePeriod(-3, 3, period.ExcludeNone), makePeriod(0, 0, period.ExcludeNone)
			parts, err := whole.Subtract(day)
			want := []string{makePeriod(-3, -1, period.ExcludeNone).String(), makePeriod(1, 3, period.ExcludeNone).String()}
			if err != nil || !reflect.DeepEqual(stringsOf(parts), want) {
				t.Fatal(parts, err)
			}
			before, after := makePeriod(-2, 0, period.ExcludeEnd), makePeriod(0, 2, period.ExcludeStart)
			gap, err := before.Gap(after)
			if err != nil || gap == nil || gap.String() != day.String() {
				t.Fatal(gap, err)
			}
			p := makePeriod(0, 1, period.ExcludeNone)
			if p.Duration().CompareAt(makePeriod(10, 11, period.ExcludeNone).Duration(), noon) != 0 {
				t.Fatal("calendar duration")
			}
			renewed, err := p.Renew()
			if err != nil || renewed.String() != makePeriod(2, 3, period.ExcludeNone).String() {
				t.Fatal(renewed, err)
			}
		})
	}
}

func TestRepeatedHourAndCalendarIteration(t *testing.T) {
	loc := zone(t, "Europe/Rome")
	utc := func(s string) time.Time {
		v, e := time.Parse(time.DateTime, s)
		if e != nil {
			t.Fatal(e)
		}
		return v.In(loc)
	}
	first, second := utc("2020-10-25 00:00:00"), utc("2020-10-25 01:00:00")
	if !period.Hour.Round(first.Add(30*time.Minute)).Equal(first) || !period.Hour.Round(second.Add(30*time.Minute)).Equal(second) {
		t.Fatal("lost offset")
	}
	if !period.Hour.Increment(first).Equal(second) || !period.Hour.Decrement(second).Equal(first) {
		t.Fatal("timeline arithmetic")
	}
	p, err := period.New(first, second, period.WithPrecision(period.Hour))
	if err != nil || p.Length() != 2 || len(slices.Collect(p.Dates())) != 1 {
		t.Fatal(p, err, p.Length(), slices.Collect(p.Dates()))
	}
	a, _ := period.New(first, first, period.WithPrecision(period.Hour))
	b, _ := period.New(second, second, period.WithPrecision(period.Hour))
	if a.Contains(second) || !a.Contains(first.Add(30*time.Minute)) {
		t.Fatal("fold containment")
	}
	if equal, e := a.Equals(b); e != nil || equal {
		t.Fatal(equal, e)
	}
	if touch, e := a.TouchesWith(b); e != nil || !touch {
		t.Fatal(touch, e)
	}
	if next, e := a.Renew(); e != nil || !next.Start().Equal(second) {
		t.Fatal(next, e)
	}
	whole, _ := period.New(first.Add(-time.Hour), second.Add(time.Hour), period.WithPrecision(period.Hour))
	parts, err := whole.Subtract(a, b)
	if err != nil || len(parts) != 2 || !parts[0].End().Equal(first.Add(-time.Hour)) || !parts[1].Start().Equal(second.Add(time.Hour)) {
		t.Fatal(parts, err)
	}
	ceiling, err := p.CeilingEnd()
	if err != nil || !ceiling.Equal(second.Add(3599*time.Second)) {
		t.Fatal(ceiling, err)
	}
	gap, err := parts[0].Gap(parts[1])
	if err != nil || gap == nil || !gap.Start().Equal(first) || !gap.End().Equal(second) {
		t.Fatal(gap, err)
	}
}

func TestDurationAndMonthOverflow(t *testing.T) {
	a := parse(t, "[2021-01-01 00,2021-01-01 01]")
	b := parse(t, "[2021-01-01 00,2021-01-01 12]")
	if !a.Duration().Equals(b.Duration()) || !a.Duration().IsSmallerThan(b.Duration()) || !b.Duration().IsLargerThan(a.Duration()) {
		t.Fatal("PHP total-day equality shortcut")
	}
	month := parse(t, "[2021-01-01,2021-02-01]")
	days := parse(t, "[2021-01-01,2021-01-31]")
	if month.Duration().CompareAt(days.Duration(), time.Date(2021, 2, 1, 0, 0, 0, 0, time.UTC)) >= 0 {
		t.Fatal("month should be shorter than thirty days from February 1")
	}
	if month.Duration().CompareAt(days.Duration(), time.Date(2021, 3, 1, 0, 0, 0, 0, time.UTC)) <= 0 {
		t.Fatal("month should be longer than thirty days from March 1")
	}
	start := time.Date(2021, 1, 31, 12, 0, 0, 0, time.UTC)
	if got := (period.Interval{Months: 1}).AddTo(start).Format(time.DateOnly); got != "2021-03-03" {
		t.Fatal(got)
	}
	p, err := period.NewExact(start, time.Date(2021, 5, 31, 12, 0, 0, 0, time.UTC), period.Month, period.ExcludeNone)
	if err != nil {
		t.Fatal(err)
	}
	var dates []string
	for date := range p.Dates() {
		dates = append(dates, date.Format(time.DateOnly))
	}
	if !reflect.DeepEqual(dates, []string{"2021-01-31", "2021-03-03", "2021-04-03", "2021-05-03"}) {
		t.Fatal(dates)
	}
}

func TestRepeatedEmptySubtractions(t *testing.T) {
	loc := zone(t, "America/Havana")
	makePeriod := func(a, b string, boundaries period.Boundaries) period.Period {
		x, err := period.ParseInLocation(time.DateTime, a+" 12:00:00", b+" 12:00:00", loc, period.WithBoundaries(boundaries))
		if err != nil {
			t.Fatal(err)
		}
		return x
	}
	whole := makePeriod("2020-03-06", "2020-03-10", period.ExcludeNone)
	empty := makePeriod("2020-03-08", "2020-03-08", period.ExcludeAll)
	parts, err := whole.Subtract(empty, empty)
	want := []string{"[2020-03-06,2020-03-08]", "[2020-03-08,2020-03-08]", "[2020-03-08,2020-03-08]", "[2020-03-08,2020-03-10]"}
	if err != nil || !reflect.DeepEqual(stringsOf(parts), want) {
		t.Fatal(parts, err)
	}
}

func TestCalendarDifferencesAreDirectional(t *testing.T) {
	start := time.Date(2021, 1, 31, 0, 0, 0, 0, time.UTC)
	end := time.Date(2021, 3, 1, 0, 0, 0, 0, time.UTC)
	if got := period.Day.Diff(start, end); got != (period.Interval{Days: 29}) {
		t.Fatal(got)
	}
	if got := period.Day.Diff(end, start); got != (period.Interval{Months: -1, Days: -1}) {
		t.Fatal(got)
	}
	p, err := period.New(start, end)
	if err != nil || p.Duration().Interval() != (period.Interval{Months: 1, Days: 1}) {
		t.Fatal(p.Duration().Interval(), err)
	}
	loc := zone(t, "America/New_York")
	p, err = period.ParseInLocation(time.DateTime, "2020-10-30 21:00:00", "2020-10-31 16:00:00", loc, period.WithPrecision(period.Minute), period.WithBoundaries(period.ExcludeStart))
	if err != nil {
		t.Fatal(err)
	}
	renewed, err := p.Renew()
	if err != nil || renewed.String() != "(2020-10-31 16:01,2020-11-01 11:00]" {
		t.Fatal(renewed, err)
	}
	// Calendar addition normalizes fractional seconds before resolving timezone fields.
	got := (period.Interval{Nanoseconds: 750000000}).AddTo(start.Add(750 * time.Millisecond))
	if !got.Equal(start.Add(1500 * time.Millisecond)) {
		t.Fatal(got)
	}
}

func TestFixedOffsetsAndMixedLocations(t *testing.T) {
	a, err := period.Parse("2020-02-01T00:00:00+01:00", "2020-02-01T00:00:00-05:00", period.WithPrecision(period.Hour))
	if err != nil || a.Duration().Interval() != (period.Interval{Hours: 6}) {
		t.Fatal(a.Duration().Interval(), err)
	}
	rome, newYork := zone(t, "Europe/Rome"), zone(t, "America/New_York")
	start := time.Date(2020, 2, 1, 0, 0, 0, 0, rome)
	end := time.Date(2020, 2, 1, 0, 0, 0, 0, newYork)
	a, err = period.New(start, end, period.WithPrecision(period.Hour))
	if err != nil {
		t.Fatal(err)
	}
	b, err := period.New(start.Add(time.Hour), end.In(rome), period.WithPrecision(period.Hour))
	if err != nil {
		t.Fatal(err)
	}
	overlap, err := a.Overlap(b)
	if err != nil || overlap == nil || overlap.String() != "[2020-02-01 01,2020-02-01 06]" {
		t.Fatal(overlap, err)
	}
	renewed, err := a.Renew()
	if err != nil || renewed.String() != "[2020-02-01 01,2020-02-01 07]" {
		t.Fatal(renewed, err)
	}
}

func TestVisualizer(t *testing.T) {
	a, b, c := parse(t, "[2018-01-01,2018-01-20]"), parse(t, "[2018-01-01,2018-01-05]"), parse(t, "[2018-01-11,2018-01-15]")
	point := parse(t, "[2018-01-10,2018-01-10]")
	got, err := period.Visualize(20, period.Block{Name: "A", Periods: period.Collection{a}}, period.Block{Name: "B", Periods: period.Collection{b, c}}, period.Block{Name: "C", Periods: period.Collection{point}})
	want := "A    [==================]\nB    [===]     [===]     \nC             =          "
	if err != nil || got != want {
		t.Fatalf("%q\nwant %q, %v", got, want, err)
	}
	if got, err := period.Visualize(5, period.Block{Name: "Point", Periods: period.Collection{point}}); err != nil || got != "Point    =    " {
		t.Fatal(got, err)
	}
	if got, err := period.Visualize(5); err != nil || got != "" {
		t.Fatal(got, err)
	}
	if _, err := period.Visualize(0); err == nil {
		t.Fatal("accepted invalid width")
	}
}
