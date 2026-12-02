package period

import (
	"slices"
	"sort"
)

// Collection is an ordered slice of periods. Slice operations provide indexing,
// appending, removal and iteration. Methods return new slices and do not mutate c.
type Collection []Period

func (c Collection) IsEmpty() bool                    { return len(c) == 0 }
func (c Collection) Add(periods ...Period) Collection { return append(slices.Clone(c), periods...) }

func (c Collection) Map(f func(Period) Period) Collection {
	result := make(Collection, len(c))
	for i, p := range c {
		result[i] = f(p)
	}
	return result
}

func (c Collection) Filter(f func(Period) bool) Collection {
	var result Collection
	for _, p := range c {
		if f(p) {
			result = append(result, p)
		}
	}
	return result
}

// Reduce folds an ordered collection into a value of any type.
func Reduce[T any](c Collection, initial T, f func(T, Period) T) T {
	for _, p := range c {
		initial = f(initial, p)
	}
	return initial
}

// Sort is stable for equal included starts.
func (c Collection) Sort() Collection {
	result := slices.Clone(c)
	sort.SliceStable(result, func(i, j int) bool { return result[i].IncludedStart().Before(result[j].IncludedStart()) })
	return result
}

// Unique keeps the last value of each bracket string in its first position,
// matching PHP. Different timezone instants with the same string are duplicates.
func (c Collection) Unique() Collection {
	var result Collection
	indices := make(map[string]int)
	for _, p := range c {
		key := p.String()
		if index, ok := indices[key]; ok {
			result[index] = p
		} else {
			indices[key] = len(result)
			result = append(result, p)
		}
	}
	return result
}

// Boundaries returns an inclusive outer range, or nil for an empty collection.
func (c Collection) Boundaries() (*Period, error) {
	if len(c) == 0 {
		return nil, nil
	}
	start, end := c[0].IncludedStart(), c[0].IncludedEnd()
	for _, p := range c[1:] {
		if p.IncludedStart().Before(start) {
			start = p.IncludedStart()
		}
		if p.IncludedEnd().After(end) {
			end = p.IncludedEnd()
		}
	}
	p, err := New(start, end, WithPrecision(c[0].precision))
	if err != nil {
		return nil, err
	}
	return &p, nil
}

func (c Collection) Gaps() (Collection, error) {
	bounds, err := c.Boundaries()
	if err != nil || bounds == nil {
		return nil, err
	}
	return bounds.Subtract(c...)
}

func (c Collection) Intersect(intersection Period) (Collection, error) {
	return intersection.OverlapAny(c...)
}

func (c Collection) Subtract(others ...Period) (Collection, error) {
	var result Collection
	for _, p := range c {
		parts, err := p.Subtract(others...)
		if err != nil {
			return nil, err
		}
		result = append(result, parts...)
	}
	return result, nil
}

// OverlapAll preserves both collections' order and duplicate intersections.
func (c Collection) OverlapAll(others ...Collection) (Collection, error) {
	result := slices.Clone(c)
	for _, other := range others {
		if len(result) == 0 || len(other) == 0 {
			result = nil
			continue
		}
		if err := result[0].checkPrecision(result...); err != nil {
			return nil, err
		}
		if err := result[0].checkPrecision(other...); err != nil {
			return nil, err
		}
		var next Collection
		for _, p := range result {
			matches, err := p.OverlapAny(other...)
			if err != nil {
				return nil, err
			}
			next = append(next, matches...)
		}
		result = next
	}
	return result, nil
}

// Union merges overlapping and touching ranges into inclusive ranges.
func (c Collection) Union() (Collection, error) {
	bounds, err := c.Boundaries()
	if err != nil || bounds == nil {
		return nil, err
	}
	gaps, err := bounds.Subtract(c...)
	if err != nil {
		return nil, err
	}
	return bounds.Subtract(gaps...)
}
