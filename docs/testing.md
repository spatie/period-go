---
title: Testing
weight: 90
---

Run `go test -race ./...` to execute the tests and examples. Run `go vet ./...` for static checks and `go mod tidy -diff` to check dependency metadata. Format code with `gofmt -w .`.

Run `go run honnef.co/go/tools/cmd/staticcheck@v0.8.2 ./...` for additional correctness and idiomatic Go checks.

The tests cover every precision and boundary style, ordered collection operations,
custom iterators, fractional constructor dates, month overflow, repeated hours,
mixed locations and thirteen historical missing or repeated midnights.

The nonempty set-operation fuzz test compares overlap, subtraction, symmetric
difference and union to an independent bitset of UTC days:

```sh
go test -run '^$' -fuzz FuzzSetOperations -fuzztime=30s
```

The port was checked against [the PHP source at e101b29](https://github.com/spatie/period/commit/e101b29f6620a86723b9f8110c3a1d107a9dc298).
A development comparison exercised 10,000 generated three-period cases across
six precisions and seven timezones. All fifteen outputs per case matched PHP,
including original and included endpoints, length, directional duration fields,
duration equality and ordering, renewal, overlaps, gaps, single and multiple
subtractions, symmetric difference, union and collection intersections.
This comparison does not replace the permanent regression tests, and it is not
a claim about every possible timezone history or date.

[The Rust port](https://github.com/spatie/period-rust) supplied additional reference
cases for calendar iteration, empty subtraction fragments and mixed-location ties.
PHP remains authoritative where the ports differ, including duration equality's
total-day shortcut. Go-specific parsing and slice behaviour are described in [usage](usage.md).
