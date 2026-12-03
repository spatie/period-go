# Complex period comparisons in Go

[![Latest version](https://img.shields.io/github/v/release/spatie/period-go?style=flat-square)](https://github.com/spatie/period-go/releases)
[![Tests](https://img.shields.io/github/actions/workflow/status/spatie/period-go/ci.yml?branch=main&style=flat-square)](https://github.com/spatie/period-go/actions/workflows/ci.yml)
[![Go Reference](https://pkg.go.dev/badge/github.com/spatie/period-go.svg)](https://pkg.go.dev/github.com/spatie/period-go)

This package adds support for comparing multiple dates with each other.
You can calculate the overlaps and differences between any number of periods,
as well as some more basic comparisons between two periods.

Periods can be constructed from Go's `time.Time` values or date strings.
Periods are always immutable, there's never the worry about your input dates being changed.

## Support us

[<img src="https://spatie.be/github-ad-image/period-go.jpg" alt="Support Spatie's open source work" width="419px" />](https://spatie.be/github-ad-click/period-go)

We invest a lot of resources into creating [best in class open source packages](https://spatie.be/open-source). You can support us by [buying one of our paid products](https://spatie.be/open-source/support-us).

We highly appreciate you sending us a postcard from your hometown, mentioning which of our package(s) you are using. You'll find our address on [our contact page](https://spatie.be/about-us). We publish all received postcards on [our virtual postcard wall](https://spatie.be/open-source/postcards).

## Installation

Requires Go 1.27 or newer. Install the package with:

```sh
go get github.com/spatie/period-go@v0.1.0
```

## Usage

### Creating periods

You're encouraged to create periods using `Parse` for strings or `New` for `time.Time` values:

```go
import (
	"fmt"

	"github.com/spatie/period-go"
)

func showPeriod() error {
	p, err := period.Parse("2021-01-01", "2021-01-31")
	if err != nil {
		return err
	}

	fmt.Println(p.Length()) // 31
	return nil
}
```

See the [documentation](https://spatie.be/docs/period-go/v1/introduction).

## Testing

```sh
go vet ./...
go run honnef.co/go/tools/cmd/staticcheck@v0.8.2 ./...
go test -race ./...
```

## Changelog

Please see [CHANGELOG](CHANGELOG.md) for more information on what has changed recently.

## Contributing

Please see [CONTRIBUTING](CONTRIBUTING.md) for details. Coding agents should read [AGENTS.md](AGENTS.md) and load the relevant skills in `.agents/skills/`.

## Security Vulnerabilities

Please review [our security policy](SECURITY.md) on how to report security vulnerabilities.

## Credits

- [Brent Roose](https://github.com/brendt), author of the [PHP package](https://github.com/spatie/period)
- [Freek Van der Herten](https://github.com/freekmurze)
- [All Contributors](https://github.com/spatie/period-go/graphs/contributors)

## License

The MIT License (MIT). Please see [License File](LICENSE.md) for more information.
