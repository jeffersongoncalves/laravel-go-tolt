![Laravel Go Tolt](banners/laravel-go-tolt.png)

# Laravel Go Tolt

[![Release](https://img.shields.io/github/v/release/jeffersongoncalves/laravel-go-tolt?style=flat-square)](https://github.com/jeffersongoncalves/laravel-go-tolt/releases)
[![Tests](https://img.shields.io/github/actions/workflow/status/jeffersongoncalves/laravel-go-tolt/tests.yml?branch=main&label=tests&style=flat-square)](https://github.com/jeffersongoncalves/laravel-go-tolt/actions/workflows/tests.yml)
[![License](https://img.shields.io/github/license/jeffersongoncalves/laravel-go-tolt?style=flat-square)](LICENSE.md)

[Tolt](https://tolt.com) affiliate API client for [Laravel for Go](https://laravel.com/go). It covers:

- programs
- partners
- customers
- clicks
- links
- commissions
- transactions (including refunds)
- promotion codes

The client is built on the framework's HTTP client, so `httpclienttest` fakes work in your tests.

Go port of [jeffersongoncalves/laravel-tolt](https://github.com/jeffersongoncalves/laravel-tolt).

> Laravel for Go is in beta (0.x). This package follows it and may break with it until 1.0.

## Installation

```bash
go get github.com/jeffersongoncalves/laravel-go-tolt
```

```go
import tolt "github.com/jeffersongoncalves/laravel-go-tolt"

laravel.Options{
	Packages: []laravel.Package{tolt.New()},
}
```

## Configuration

| Env | Default |
|---|---|
| `TOLT_API_KEY` | none (sent as a bearer token) |
| `TOLT_PROGRAM_ID` | none |
| `TOLT_BASE_URL` | `https://api.tolt.com/v1` |

`TOLT_PROGRAM_ID` is added when it's missing from:

- every `List` query
- new partners

## Usage

Partners, customers, links, commissions, transactions and promotion codes share five calls: `List`, `Find`, `Create`, `Update` (a `PUT`) and `Delete`.

```go
func affiliates(r *web.Request) *web.Response {
	tl := tolt.From(r)

	tl.ListPrograms(r)
	tl.Partners().List(r, url.Values{"limit": {"25"}})
	tl.Partners().Create(r, tolt.Object{"email": "ada@acme.com", "first_name": "Ada"})
	tl.CreateClick(r, tolt.Object{"partner_id": "prt_1", "page": "/pricing"})
	tl.Transactions().Create(r, tolt.Object{"customer_id": "cus_1", "amount": 4900})
	tl.RefundTransaction(r, "tx_1")
	tl.PromotionCodes().Delete(r, "code_1")
	// ...
}
```

`tolt.WithConfig(cfg)` builds a client without the package's env reading.

## Errors

Every call returns the decoded JSON (`any`). The PHP package throws `ToltException`. Here you get an error instead:

- `*tolt.APIError{Status, Message}` for a non-2xx answer. `Message` is the first match of:
  1. the body's `message`
  2. the body's `error`
  3. the body's `error.message`
  4. the raw body
  5. a generic text
- The HTTP client's own errors for transport failures.

## Testing

```bash
go test ./...
```

## License

The MIT License (MIT). See [LICENSE](LICENSE.md).
