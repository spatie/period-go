package period

import "time"

func (p Period) StartsBefore(t time.Time) bool     { return p.IncludedStart().Before(p.precision.Round(t)) }
func (p Period) StartsBeforeOrAt(t time.Time) bool { return !p.StartsAfter(t) }
func (p Period) StartsAfter(t time.Time) bool      { return p.IncludedStart().After(p.precision.Round(t)) }
func (p Period) StartsAfterOrAt(t time.Time) bool  { return !p.StartsBefore(t) }
func (p Period) StartsAt(t time.Time) bool {
	return p.IncludedStart().Unix() == p.precision.Round(t).Unix()
}
func (p Period) EndsBefore(t time.Time) bool     { return p.IncludedEnd().Before(p.precision.Round(t)) }
func (p Period) EndsBeforeOrAt(t time.Time) bool { return !p.EndsAfter(t) }
func (p Period) EndsAfter(t time.Time) bool      { return p.IncludedEnd().After(p.precision.Round(t)) }
func (p Period) EndsAfterOrAt(t time.Time) bool  { return !p.EndsBefore(t) }
func (p Period) EndsAt(t time.Time) bool {
	return p.IncludedEnd().Unix() == p.precision.Round(t).Unix()
}

func (p Period) Contains(t time.Time) bool {
	t = p.precision.Round(t)
	return !t.Before(p.IncludedStart()) && !t.After(p.IncludedEnd())
}

// ContainsPeriod, unlike overlap and equality, permits different precisions.
func (p Period) ContainsPeriod(other Period) bool {
	return !other.IncludedStart().Before(p.IncludedStart()) && !other.IncludedEnd().After(p.IncludedEnd())
}

func (p Period) checkPrecision(others ...Period) error {
	for _, other := range others {
		if p.precision != other.precision {
			return ErrPrecisionMismatch
		}
	}
	return nil
}

// Equals compares included endpoint timestamps to whole seconds, as PHP does.
func (p Period) Equals(other Period) (bool, error) {
	if err := p.checkPrecision(other); err != nil {
		return false, err
	}
	return p.IncludedStart().Unix() == other.IncludedStart().Unix() && p.IncludedEnd().Unix() == other.IncludedEnd().Unix(), nil
}

func (p Period) OverlapsWith(other Period) (bool, error) {
	if err := p.checkPrecision(other); err != nil {
		return false, err
	}
	return !p.IncludedStart().After(other.IncludedEnd()) && !other.IncludedStart().After(p.IncludedEnd()), nil
}

func (p Period) TouchesWith(other Period) (bool, error) {
	if err := p.checkPrecision(other); err != nil {
		return false, err
	}
	if p.IncludedEnd().Before(other.IncludedStart()) {
		return p.precision.Increment(p.IncludedEnd()).Equal(p.precision.Round(other.IncludedStart())), nil
	}
	if other.IncludedEnd().Before(p.IncludedStart()) {
		return p.precision.Increment(other.IncludedEnd()).Equal(p.precision.Round(p.IncludedStart())), nil
	}
	return false, nil
}

// fromIncluded retains the receiver's boundary style and custom iterator.
func (p Period) fromIncluded(start, end time.Time) (Period, error) {
	start, end = p.precision.Round(start), p.precision.Round(end)
	if p.IsStartExcluded() {
		start = p.precision.Decrement(start)
	}
	if p.IsEndExcluded() {
		end = p.precision.Increment(end)
	}
	p.start, p.end = start, end
	return p, p.validate()
}

// Overlap intersects every supplied period. No others or no overlap returns nil.
func (p Period) Overlap(others ...Period) (*Period, error) {
	if err := p.checkPrecision(others...); err != nil {
		return nil, err
	}
	if len(others) == 0 {
		return nil, nil
	}
	for _, other := range others {
		start, end := p.IncludedStart(), p.IncludedEnd()
		if !other.IncludedStart().Before(start) {
			start = other.IncludedStart()
		}
		if !other.IncludedEnd().After(end) {
			end = other.IncludedEnd()
		}
		if start.After(end) {
			return nil, nil
		}
		var err error
		p, err = p.fromIncluded(start, end)
		if err != nil {
			return nil, err
		}
	}
	return &p, nil
}

// OverlapAny preserves the input order and duplicate pairwise overlaps.
func (p Period) OverlapAny(others ...Period) (Collection, error) {
	var result Collection
	for _, other := range others {
		overlap, err := p.Overlap(other)
		if err != nil {
			return nil, err
		}
		if overlap != nil {
			result = append(result, *overlap)
		}
	}
	return result, nil
}

// Gap returns nil when periods overlap or touch. Gaps include both endpoints.
func (p Period) Gap(other Period) (*Period, error) {
	overlap, err := p.OverlapsWith(other)
	if err != nil {
		return nil, err
	}
	touch, err := p.TouchesWith(other)
	if err != nil {
		return nil, err
	}
	if overlap || touch {
		return nil, nil
	}
	before, after := p, other
	if !p.IncludedStart().Before(other.IncludedEnd()) {
		before, after = other, p
	}
	start := p.precision.Round(p.precision.shift(before.IncludedEnd(), 1))
	end := p.precision.Round(p.precision.shift(after.IncludedStart(), -1))
	result := Period{start: start, end: end, precision: p.precision, iterator: p.iterator}
	return &result, result.validate()
}

// Subtract removes the supplied periods and preserves the receiver's boundaries.
// Empty excluded periods retain PHP's fragment behavior instead of being dropped.
func (p Period) Subtract(others ...Period) (Collection, error) {
	if err := p.checkPrecision(others...); err != nil {
		return nil, err
	}
	if len(others) > 1 {
		remaining := Collection{p}
		for _, other := range others {
			subtraction, err := p.Subtract(other)
			if err != nil {
				return nil, err
			}
			remaining, err = remaining.OverlapAll(subtraction)
			if err != nil {
				return nil, err
			}
		}
		return remaining, nil
	}
	if len(others) == 0 {
		return Collection{p}, nil
	}
	other := others[0]
	overlap, _ := p.OverlapsWith(other)
	if !overlap {
		return Collection{p}, nil
	}
	var result Collection
	if p.IncludedStart().Before(other.IncludedStart()) {
		part, err := p.fromIncluded(p.IncludedStart(), p.precision.shift(other.IncludedStart(), -1))
		if err != nil {
			return nil, err
		}
		result = append(result, part)
	}
	if p.IncludedEnd().After(other.IncludedEnd()) {
		part, err := p.fromIncluded(p.precision.shift(other.IncludedEnd(), 1), p.IncludedEnd())
		if err != nil {
			return nil, err
		}
		result = append(result, part)
	}
	return result, nil
}

func (p Period) DiffSymmetric(other Period) (Collection, error) {
	overlap, err := p.OverlapsWith(other)
	if err != nil {
		return nil, err
	}
	if !overlap {
		return Collection{p, other}, nil
	}
	bounds, err := (Collection{p, other}).Boundaries()
	if err != nil {
		return nil, err
	}
	common, err := p.Overlap(other)
	if err != nil {
		return nil, err
	}
	if common == nil {
		return nil, ErrInvalidPeriod
	}
	return bounds.Subtract(*common)
}

// Renew creates the next period using the same calendar difference and boundaries.
func (p Period) Renew() (Period, error) {
	interval := p.precision.Diff(p.IncludedStart(), p.IncludedEnd())
	start := p.precision.shift(p.IncludedEnd(), 1)
	end := interval.AddTo(start)
	p.start, p.end = p.precision.Round(start), p.precision.Round(end)
	return p, p.validate()
}
