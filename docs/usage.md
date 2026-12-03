---
title: Usage
weight: 3
---

## Creating periods

You're encouraged to create periods using `Parse` for strings or `New` for `time.Time` values:

```go
func january() (period.Period, error) {
	return period.Parse("2021-01-01", "2021-01-31")
}
```

Import `github.com/spatie/period-go` and the standard library packages used by each example.

Both constructors round dates down. The default precision is `period.Day` and
the default boundaries are `period.ExcludeNone`. Use `NewExact` to preserve
unrounded dates and fractional seconds, explicitly providing precision and boundaries.

Before discussing the API provided by this package, it's important to understand
both how precision and boundaries are used.

### Precision

Date precision is of utmost importance if you want to reliably compare two periods.
The following example:

> Given two periods, `[2021-01-01, 2021-01-15]` and `[2021-01-15, 2021-01-31]`, do they overlap?

At first glance the answer is "yes", they overlap on `2021-01-15`.
But what if the first period ends at `2021-01-15 10:00:00`,
while the second starts at `2021-01-15 15:00:00`?
Now they don't anymore!

This is why this package requires you to specify a precision with each period.
Only periods with the same precision can be compared, except `ContainsPeriod`.

A more in-depth explanation on why precision is so important can be found
[here](https://stitcher.io/blog/comparing-dates).
A period's precision can be specified when constructing that period:

```go
func dailyPeriod() (period.Period, error) {
	return period.Parse("2021-01-01", "2021-02-01",
		period.WithPrecision(period.Day),
	)
}
```

The available options, from coarsest to finest, are `period.Year`, `period.Month`,
`period.Day`, `period.Hour`, `period.Minute` and `period.Second`.

### Boundaries

By default, period comparisons are done with included boundaries.
This means that these two periods overlap:

```go
func periodsOverlap() (bool, error) {
	a, err := period.Parse("2021-01-01", "2021-02-01")
	if err != nil {
		return false, err
	}
	b, err := period.Parse("2021-02-01", "2021-02-28")
	if err != nil {
		return false, err
	}
	return a.OverlapsWith(b) // true, nil
}
```

The length of a period will also include both boundaries. A period from
`2021-01-01` through `2021-01-31` has length `31`.
It's possible to override the boundary behaviour:

```go
func excludingEnd() (period.Period, error) {
	return period.Parse("2021-01-01", "2021-02-01",
		period.WithBoundaries(period.ExcludeEnd),
	)
}
```

The four types of boundary exclusion are `period.ExcludeNone`,
`period.ExcludeStart`, `period.ExcludeEnd` and `period.ExcludeAll`.
Excluded endpoints move inward by one precision unit.

For day, hour, minute and second precision, `Length` returns `0` when boundary
exclusions move the included start after the included end and iteration yields no dates:

```go
func emptyPeriod() error {
	empty, err := period.Parse("2021-01-01", "2021-01-01",
		period.WithBoundaries(period.ExcludeAll),
	)
	if err != nil {
		return err
	}
	fmt.Println(empty.Length()) // 0
	return nil
}
```

Length and iterator count can differ across daylight-saving transitions.

## Reference

The `Period` type offers an API to interact and compare with other periods and collections of periods.
Start and end date comparisons use the period's precision and its included boundaries:

- `StartsBefore(time.Time) bool`, `StartsBeforeOrAt(time.Time) bool`
- `StartsAfter(time.Time) bool`, `StartsAfterOrAt(time.Time) bool`
- `StartsAt(time.Time) bool`
- `EndsBefore(time.Time) bool`, `EndsBeforeOrAt(time.Time) bool`
- `EndsAfter(time.Time) bool`, `EndsAfterOrAt(time.Time) bool`
- `EndsAt(time.Time) bool`
- `OverlapsWith(Period) (bool, error)` determines whether periods overlap
- `TouchesWith(Period) (bool, error)` determines whether periods are adjacent without overlap
- `Contains(time.Time) bool` determines whether a date lies within the period
- `ContainsPeriod(Period) bool` determines whether another period is contained, permitting different precisions
- `Equals(Period) (bool, error)` compares included endpoint timestamps at whole-second resolution

Comparisons between periods with different precisions return `ErrPrecisionMismatch`,
except containment.

### `Overlap(others ...Period) (*Period, error)`

Overlaps two or more periods on each other. The resulting period is the
intersection of all periods combined.

![Overlap](/docs/period-go/v1/img/period-overlap.png)

### `OverlapAny(others ...Period) (Collection, error)`

Overlaps two or more periods on each other. Each pairwise overlap is added to a
collection which will be returned as the final result.

![Overlap any](/docs/period-go/v1/img/period-overlap-any.png)

### `Subtract(others ...Period) (Collection, error)`

Subtracts one or more periods from the main period. This is the inverse operation
of overlap.

![Subtract](/docs/period-go/v1/img/period-subtract.png)

### `Gap(other Period) (*Period, error)`

Gets the gap between two periods, or `nil, nil` if the periods overlap or touch.

![Gap](/docs/period-go/v1/img/period-gap.png)

### `DiffSymmetric(other Period) (Collection, error)`

Performs a [symmetric diff](https://www.math-only-math.com/symmetric-difference-using-Venn-diagram.html)
between two periods, keeping dates present in either but not both.

![Symmetric difference](/docs/period-go/v1/img/period-diff-symmetric.png)

### `Renew() (Period, error)`

Renews the current period, creating a new period with the same calendar duration
that happens after the current period.

![Renew](/docs/period-go/v1/img/period-renew.png)

### Getters

- `IsStartIncluded() bool`, `IsStartExcluded() bool`
- `IsEndIncluded() bool`, `IsEndExcluded() bool`
- `Start() time.Time`, `IncludedStart() time.Time`
- `End() time.Time`, `IncludedEnd() time.Time`
- `CeilingEnd(precision ...Precision) (time.Time, error)` returns the included end's last second, defaulting to the period's precision. An optional coarser precision is allowed, but a finer precision returns `ErrCeilingPrecision`
- `Length() int64`
- `Duration() Duration`
- `Precision() Precision`
- `Boundaries() Boundaries`

## Collections

The `Collection` type is an ordered slice of periods and has some useful methods
on its own. Use `period.Collection{a, b}` to create one.

### `OverlapAll(others ...Collection) (Collection, error)`

Overlaps all collection periods on each other.

![Collection overlap all](/docs/period-go/v1/img/collection-overlap-all.png)

### `Subtract(others ...Period) (Collection, error)`

Subtracts a period or a collection of periods from a period collection.
Pass `others...` to subtract another collection.

![Collection subtract](/docs/period-go/v1/img/collection-subtract.png)

### `Boundaries() (*Period, error)`

Creates a new period representing the outer boundaries of the collection.

![Collection boundaries](/docs/period-go/v1/img/collection-boundaries.png)

### `Gaps() (Collection, error)`

Gives the gaps for all periods within this collection.

![Collection gaps](/docs/period-go/v1/img/collection-gaps.png)

### `Intersect(intersection Period) (Collection, error)`

Intersects the given period with every period within a collection. The result is
a new collection of overlapping periods. When there's no overlap, the original
period is discarded.

![Collection intersect](/docs/period-go/v1/img/collection-intersect.png)

### `Union() (Collection, error)`

Merges all periods in the collection with overlapping or touching ranges.

![Collection union](/docs/period-go/v1/img/collection-union.png)

### Utilities

- `Add(periods ...Period) Collection` copies the collection with periods appended
- `Map(func(Period) Period) Collection` maps periods into a new collection
- `period.Reduce[T](Collection, T, func(T, Period) T) T` folds periods in input order
- `Filter(func(Period) bool) Collection` keeps matching periods
- `IsEmpty() bool`
- `Sort() Collection` is a stable sort by included start
- `Unique() Collection` removes duplicate string representations, keeping the last value at its first position

Use Go's `len`, indexing and `range` for ordinary slice operations.

## Compatibility

You can construct a `Period` from any Go `time.Time` value:

```go
func fromDates() (period.Period, error) {
	start := time.Date(2021, time.January, 1, 0, 0, 0, 0, time.UTC)
	end := time.Date(2021, time.January, 31, 0, 0, 0, 0, time.UTC)
	return period.New(start, end)
}
```

`Parse` accepts ISO years, months, dates, local date-times and RFC3339 timestamps.
Dates without an offset use UTC. To keep a named timezone, pass `time.Time`
values in that location to `New`, or use `ParseInLocation` with a Go time layout.

As soon as a period is constructed, all further operations on it are immutable.
There's never the danger of changing the input dates.

You can iterate a `Period` with the precision specified on creation:

```go
func printDates(p period.Period) {
	for date := range p.Dates() {
		fmt.Println(date.Format(time.DateOnly))
	}
}
```

### Custom date iteration

Use `WithIterator` to customize date iteration, instead of overriding PHP's `getIterator`.
Call `CalendarDates` inside the callback to use the built-in iterator:

```go
func weekdayIterator() period.Option {
	return period.WithIterator(func(p period.Period) iter.Seq[time.Time] {
		return func(yield func(time.Time) bool) {
			for date := range p.CalendarDates() {
				if date.Weekday() == time.Saturday || date.Weekday() == time.Sunday {
					continue
				}
				if !yield(date) {
					return
				}
			}
		}
	})
}
```

Pass `weekdayIterator()` to `New` or `Parse`. Day and sub-day `Length` still use their
arithmetic rather than this callback.

## Visualizing periods

You can visualize one or more periods as well as collections to see how they
relate to one another. Supply ordered named rows, wrapping a single period in a
one-entry collection:

```go
func visualize(a, b period.Period, overlaps period.Collection) (string, error) {
	return period.Visualize(27,
		period.Block{Name: "A", Periods: period.Collection{a}},
		period.Block{Name: "B", Periods: period.Collection{b}},
		period.Block{Name: "OVERLAP", Periods: overlaps},
	)
}
```

The visualizer returns a string with one line per row.
