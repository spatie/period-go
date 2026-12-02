---
title: Installation and setup
weight: 2
---

Requires Go 1.27 or newer. You can install the package with:

```sh
go get github.com/spatie/period-go@v0.1.0
```

The package has no external Go dependencies and does not require Laravel.

Named timezones use the system timezone database. In an application without
system tzdata, add `import _ "time/tzdata"` to embed Go's database.
