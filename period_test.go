package period_test

import (
	"errors"
	"fmt"
	"iter"
	"reflect"
	"slices"
	"strings"
	"testing"
	"time"
	_ "time/tzdata"

	"github.com/spatie/period-go"
)

func parse(t *testing.T, s string) period.Period {
	t.Helper()
	p, err := period.FromString(s)
	if err != nil {
		t.Fatal(err)
	}
	return p
}

func stringsOf(c period.Collection) []string {
	result := make([]string, len(c))
	for i, p := range c {
		result[i] = p.String()
	}
	return result
}

func TestConstructionAndPrecision(t *testing.T) {
	for _, tc := range []struct {
		unit                period.Precision
		start, end, ceiling string
		length              int64
	}{
		{period.Year, "2018-01-01 00:00:00", "2018-01-01 00:00:00", "2018-12-31 23:59:59", 1},
		{period.Month, "2018-02-01 00:00:00", "2018-03-01 00:00:00", "2018-03-31 23:59:59", 2},
		{period.Day, "2018-02-05 00:00:00", "2018-03-05 00:00:00", "2018-03-05 23:59:59", 29},
		{period.Hour, "2018-02-05 11:00:00", "2018-03-05 11:00:00", "2018-03-05 11:59:59", 673},
		{period.Minute, "2018-02-05 11:11:00", "2018-03-05 11:11:00", "2018-03-05 11:11:59", 40321},
		{period.Second, "2018-02-05 11:11:11", "2018-03-05 11:11:11", "2018-03-05 11:11:11", 2419201},
	} {
		t.Run(tc.unit.String(), func(t *testing.T) {
			p, err := period.Parse("2018-02-05 11:11:11", "2018-03-05 11:11:11", period.WithPrecision(tc.unit))
			if err != nil {
				t.Fatal(err)
			}
			if p.Start().Format(time.DateTime) != tc.start || p.End().Format(time.DateTime) != tc.end || p.Length() != tc.length {
				t.Fatalf("%v length %d", p, p.Length())
			}
			ceiling, err := p.CeilingEnd()
			if err != nil || ceiling.Format(time.DateTime) != tc.ceiling {
				t.Fatalf("ceiling %v, %v", ceiling, err)
			}
			roundtrip, err := period.FromString(p.String())
			if err != nil {
				t.Fatal(err)
			}
			if equal, _ := p.Equals(roundtrip); !equal {
				t.Fatal("round trip", roundtrip)
			}
		})
	}
	custom, err := period.ParseInLocation("02/01/2006", "03/02/2024", "29/02/2024", time.UTC)
	if err != nil || custom.Length() != 27 {
		t.Fatalf("custom %v %v", custom, err)
	}
	if ceiling, err := custom.CeilingEnd(period.Month); err != nil || ceiling.Format(time.DateTime) != "2024-02-29 23:59:59" {
		t.Fatal(ceiling, err)
	}
	if _, err := custom.CeilingEnd(period.Hour); !errors.Is(err, period.ErrCeilingPrecision) {
		t.Fatal(err)
	}
	for _, s := range []string{"", "[2021,2022", "[2021,2022-01]", "[2021-02-30,2021-03-01]", "[2022,2021]", "[2021,2022,2023]"} {
		if _, err := period.FromString(s); !errors.Is(err, period.ErrInvalidPeriod) {
			t.Errorf("accepted %q: %v", s, err)
		}
	}
	if _, err := period.Parse("2021-01-01", "2021-01-02", period.WithPrecision(99)); !errors.Is(err, period.ErrInvalidPrecision) {
		t.Fatal(err)
	}
	if _, err := period.Parse("2021-01-01", "2021-01-02", period.WithBoundaries(99)); !errors.Is(err, period.ErrInvalidBoundaries) {
		t.Fatal(err)
	}
	if _, err := period.Parse("2021-01-01 23:00:00", "2021-01-01 01:00:00"); err != nil {
		t.Fatal("round before comparing", err)
	}
}

func TestBoundaryLengthsAndIteration(t *testing.T) {
	for unit := period.Year; unit <= period.Second; unit++ {
		for b := period.ExcludeNone; b <= period.ExcludeAll; b++ {
			p, err := period.Parse("2024-01-01 00:00:00", "2024-01-01 00:00:00", period.WithPrecision(unit), period.WithBoundaries(b))
			if err != nil {
				t.Fatal(err)
			}
			want := int64(0)
			if b == period.ExcludeNone {
				want = 1
			}
			if p.Length() != want || int64(len(slices.Collect(p.Dates()))) != want {
				t.Fatalf("%v %v length %d", unit, b, p.Length())
			}
		}
	}
	for _, tc := range []struct {
		s      string
		length int64
	}{
		{"[2016,2019]", 4}, {"(2016,2019]", 3}, {"(2016,2019)", 2},
		{"[2016-01,2019-07]", 43}, {"(2016-01,2019-07)", 41},
		{"[2018-01-01,2018-01-31]", 31}, {"(2018-01-01,2018-01-31)", 29},
		{"[2018-01-01 00,2018-01-01 23]", 24}, {"(2018-01-01 00:00,2018-01-01 23:59)", 1438},
		{"[2018-01-01 00:00:00,2018-01-01 23:59:22]", 86363},
	} {
		p := parse(t, tc.s)
		if p.Length() != tc.length || int64(len(slices.Collect(p.Dates()))) != tc.length {
			t.Fatalf("%v length %d", p, p.Length())
		}
	}
	p := parse(t, "[2021-01-01,2021-01-31]")
	n := 0
	for range p.Dates() {
		n++
		break
	}
	if n != 1 {
		t.Fatal("early break", n)
	}
}

func TestComparisonsAndMismatch(t *testing.T) {
	p := parse(t, "(2021-01-01,2021-01-05)")
	date := time.Date(2021, 1, 2, 23, 59, 59, 0, time.UTC)
	if !p.StartsAt(date) || p.StartsBefore(date) || p.StartsAfter(date) || !p.StartsBeforeOrAt(date) || !p.StartsAfterOrAt(date) || !p.Contains(date) {
		t.Fatal("start comparisons")
	}
	date = date.AddDate(0, 0, 2)
	if !p.EndsAt(date) || p.EndsBefore(date) || p.EndsAfter(date) || !p.EndsBeforeOrAt(date) || !p.EndsAfterOrAt(date) {
		t.Fatal("end comparisons")
	}
	if !p.StartsBefore(date) || !p.EndsAfter(date.AddDate(0, 0, -2)) || !p.ContainsPeriod(parse(t, "[2021-01-03 00,2021-01-03 23]")) {
		t.Fatal("comparisons")
	}
	same := parse(t, "[2021-01-02,2021-01-04]")
	if ok, err := p.Equals(same); err != nil || !ok {
		t.Fatal(ok, err)
	}
	other := parse(t, "[2022-01,2022-02]")
	checks := []func() error{
		func() error { _, e := p.OverlapsWith(other); return e }, func() error { _, e := p.TouchesWith(other); return e },
		func() error { _, e := p.Equals(other); return e }, func() error { _, e := p.Overlap(other); return e },
		func() error { _, e := p.Subtract(other); return e }, func() error { _, e := p.Gap(other); return e },
		func() error { _, e := p.DiffSymmetric(other); return e },
		func() error { _, e := (period.Collection{p, other}).OverlapAll(period.Collection{same}); return e },
	}
	for _, check := range checks {
		if err := check(); !errors.Is(err, period.ErrPrecisionMismatch) {
			t.Fatal(err)
		}
	}
}

func TestOperationsKeepBoundaryStyle(t *testing.T) {
	for _, tc := range []struct{ a, b, overlap, subtract string }{
		{"[2021-01-01,2021-02-01)", "[2021-01-15,2021-02-01]", "[2021-01-15,2021-02-01)", "[2021-01-01,2021-01-15)"},
		{"[2021-01-01,2021-02-01)", "(2021-01-15,2021-02-01]", "[2021-01-16,2021-02-01)", "[2021-01-01,2021-01-16)"},
		{"(2021-01-01,2021-02-01]", "[2021-01-01,2021-01-10)", "(2021-01-01,2021-01-09]", "(2021-01-09,2021-02-01]"},
		{"(2021-01-01,2021-02-01)", "(2021-01-10,2021-01-15)", "(2021-01-10,2021-01-15)", "(2021-01-01,2021-01-11)|(2021-01-14,2021-02-01)"},
	} {
		a, b := parse(t, tc.a), parse(t, tc.b)
		o, e := a.Overlap(b)
		if e != nil || o == nil || o.String() != tc.overlap {
			t.Fatalf("overlap %v %v", o, e)
		}
		s, e := a.Subtract(b)
		if e != nil || strings.Join(stringsOf(s), "|") != tc.subtract {
			t.Fatalf("subtract %v %v", s, e)
		}
	}
	a, b := parse(t, "[2021-01-01,2021-01-05]"), parse(t, "[2021-01-08,2021-01-10]")
	for _, pair := range [][2]period.Period{{a, b}, {b, a}} {
		gap, err := pair[0].Gap(pair[1])
		if err != nil || gap == nil || gap.String() != "[2021-01-06,2021-01-07]" {
			t.Fatal(gap, err)
		}
	}
	next, err := a.Renew()
	if err != nil || next.String() != "[2021-01-06,2021-01-10]" {
		t.Fatal(next, err)
	}
	if touch, err := a.TouchesWith(next); err != nil || !touch {
		t.Fatal(touch, err)
	}
	if gap, err := a.Gap(next); err != nil || gap != nil {
		t.Fatal(gap, err)
	}
	if overlap, err := a.Overlap(); err != nil || overlap != nil {
		t.Fatal(overlap, err)
	}
}

func TestCollections(t *testing.T) {
	a, b, c := parse(t, "[2021-01-01,2021-01-05]"), parse(t, "[2021-01-04,2021-01-08]"), parse(t, "[2021-01-12,2021-01-14]")
	collection := period.Collection{c, a, b, a}
	ordered := collection.Unique().Sort()
	if !reflect.DeepEqual(stringsOf(ordered), []string{a.String(), b.String(), c.String()}) || len(collection) != 4 {
		t.Fatal(ordered, collection)
	}
	if got := ordered.Add(a); len(got) != 4 || len(ordered) != 3 {
		t.Fatal(got)
	}
	if got := ordered.Filter(func(p period.Period) bool { return p.Start().Day() > 1 }); len(got) != 2 {
		t.Fatal(got)
	}
	if got := period.Reduce(ordered, int64(0), func(n int64, p period.Period) int64 { return n + p.Length() }); got != 13 {
		t.Fatal(got)
	}
	if got := ordered.Map(func(p period.Period) period.Period { return a }); len(got) != 3 || got[2].String() != a.String() {
		t.Fatal(got)
	}
	for _, tc := range []struct {
		name string
		run  func() (period.Collection, error)
		want []string
	}{
		{"union", ordered.Union, []string{"[2021-01-01,2021-01-08]", c.String()}},
		{"gaps", ordered.Gaps, []string{"[2021-01-09,2021-01-11]"}},
		{"subtract", func() (period.Collection, error) { return ordered.Subtract(b) }, []string{"[2021-01-01,2021-01-03]", c.String()}},
		{"intersect", func() (period.Collection, error) { return ordered.Intersect(b) }, []string{"[2021-01-04,2021-01-05]", b.String()}},
		{"overlap all", func() (period.Collection, error) {
			return (period.Collection{b, a}).OverlapAll(period.Collection{c, a, b})
		}, []string{"[2021-01-04,2021-01-05]", b.String(), a.String(), "[2021-01-04,2021-01-05]"}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			got, err := tc.run()
			if err != nil || !reflect.DeepEqual(stringsOf(got), tc.want) {
				t.Fatal(got, err)
			}
		})
	}
	bounds, err := ordered.Boundaries()
	if err != nil || bounds.String() != "[2021-01-01,2021-01-14]" {
		t.Fatal(bounds, err)
	}
	var empty period.Collection
	if bounds, err := empty.Boundaries(); err != nil || bounds != nil {
		t.Fatal(bounds, err)
	}
	if gaps, err := empty.Gaps(); err != nil || !gaps.IsEmpty() {
		t.Fatal(gaps, err)
	}
	if union, err := empty.Union(); err != nil || !union.IsEmpty() {
		t.Fatal(union, err)
	}
}

func TestExactDatesAndCustomIterator(t *testing.T) {
	for unit := period.Year; unit <= period.Second; unit++ {
		start := time.Date(2024, 1, 1, 0, 0, 0, 750000000, time.UTC)
		var next time.Time
		switch unit {
		case period.Year:
			next = start.AddDate(1, 0, 0)
		case period.Month:
			next = start.AddDate(0, 1, 0)
		case period.Day:
			next = start.AddDate(0, 0, 1)
		case period.Hour:
			next = start.Add(time.Hour)
		case period.Minute:
			next = start.Add(time.Minute)
		case period.Second:
			next = start.Add(time.Second)
		}
		p, err := period.NewExact(start, next.Add(-500*time.Millisecond), unit, period.ExcludeStart)
		if err != nil || p.Length() != 1 || len(slices.Collect(p.Dates())) != 1 {
			t.Fatalf("%v %v %v length %d", unit, p, err, p.Length())
		}
	}
	for _, unit := range []period.Precision{period.Month, period.Year} {
		p, err := period.Parse("2024-01-01", "2024-06-01", period.WithPrecision(unit), period.WithIterator(func(p period.Period) iter.Seq[time.Time] {
			return func(yield func(time.Time) bool) { yield(p.Start()) }
		}))
		if err != nil || p.Length() != 1 {
			t.Fatal(p, err)
		}
		next, err := p.Renew()
		if err != nil || next.Length() != 1 {
			t.Fatal("iterator not inherited", next, err)
		}
		overlap, err := p.Overlap(p)
		if err != nil || overlap == nil || overlap.Length() != 1 {
			t.Fatal(overlap, err)
		}
	}
	start := time.Date(2024, 1, 1, 23, 0, 0, 0, time.UTC)
	p, err := period.NewExact(start, start.Add(2*time.Hour), period.Day, period.ExcludeNone)
	if err != nil || p.Length() != 1 {
		t.Fatal(p, err)
	}
}

func ExampleParse() {
	p, err := period.Parse("2021-01-01", "2021-01-31")
	if err != nil {
		panic(err)
	}
	fmt.Println(p.Length())
	fmt.Println(p)
	// Output:
	// 31
	// [2021-01-01,2021-01-31]
}

func ExampleCollection_Union() {
	a, _ := period.Parse("2021-01-01", "2021-01-15")
	b, _ := period.Parse("2021-01-10", "2021-01-31")
	union, err := (period.Collection{a, b}).Union()
	if err != nil {
		panic(err)
	}
	fmt.Println(union)
	// Output: [[2021-01-01,2021-01-31]]
}
