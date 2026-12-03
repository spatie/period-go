---
title: Introduction
weight: 1
---

This package adds support for comparing multiple dates with each other.
You can calculate the overlaps and differences between any number of periods,
as well as some more basic comparisons between two periods.

Periods can be constructed from Go's `time.Time` values or date strings.
Periods are always immutable, so there's never the worry about your input dates being changed.

```go
func showPeriod() error {
	p, err := period.Parse("2021-01-01", "2021-01-31")
	if err != nil {
		return err
	}
	fmt.Println(p.Length()) // 31
	return nil
}
```

Examples use `github.com/spatie/period-go` as `period`, and standard library
packages such as `fmt` and `time` where needed.

Start with [installation and setup](installation-and-setup.md), then read [usage](usage.md).
