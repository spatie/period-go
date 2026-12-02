package period_test

import (
	"testing"
	"time"

	"github.com/spatie/period-go"
)

// A bitset of UTC calendar days is an independent model for nonempty ranges.
// Excluded empty ranges have PHP-specific fragment behavior tested separately.
func FuzzSetOperations(f *testing.F) {
	f.Add(uint8(2), uint8(11), uint8(7), uint8(13), uint8(0), uint8(3))
	f.Add(uint8(20), uint8(7), uint8(0), uint8(3), uint8(2), uint8(1))
	f.Fuzz(func(t *testing.T, aStart, aLength, bStart, bLength, ab, bb uint8) {
		makePeriod := func(start, length, b uint8) (period.Period, uint64) {
			x := int(start % 24)
			y := x + int(length%12) + 2
			first, last := x, y
			if b&1 != 0 {
				first++
			}
			if b&2 != 0 {
				last--
			}
			var mask uint64
			for i := first; i <= last; i++ {
				mask |= 1 << i
			}
			base := time.Date(2024, 1, 1, 0, 0, 0, 0, time.UTC)
			p, err := period.New(base.AddDate(0, 0, x), base.AddDate(0, 0, y), period.WithBoundaries(period.Boundaries(b%4)))
			if err != nil {
				t.Fatal(err)
			}
			return p, mask
		}
		a, am := makePeriod(aStart, aLength, ab)
		b, bm := makePeriod(bStart, bLength, bb)
		maskOf := func(c period.Collection) uint64 {
			var mask uint64
			base := time.Date(2024, 1, 1, 0, 0, 0, 0, time.UTC).Unix()
			for _, p := range c {
				for date := range p.Dates() {
					mask |= 1 << uint((date.Unix()-base)/86400)
				}
			}
			return mask
		}
		subtract, err := a.Subtract(b)
		if err != nil || maskOf(subtract) != am&^bm {
			t.Fatalf("subtract %v %v: %v %v", a, b, subtract, err)
		}
		diff, err := a.DiffSymmetric(b)
		if err != nil || maskOf(diff) != am^bm {
			t.Fatalf("symmetric %v %v: %v %v", a, b, diff, err)
		}
		overlap, err := a.OverlapAny(b)
		if err != nil || maskOf(overlap) != am&bm {
			t.Fatalf("overlap %v %v: %v %v", a, b, overlap, err)
		}
		union, err := (period.Collection{a, b}).Union()
		if err != nil || maskOf(union) != am|bm {
			t.Fatalf("union %v %v: %v %v", a, b, union, err)
		}
	})
}
