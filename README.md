![Laravel Go Ahrefs](banners/laravel-go-ahrefs.png)

# Laravel Go Ahrefs

[![Release](https://img.shields.io/github/v/release/jeffersongoncalves/laravel-go-ahrefs?style=flat-square)](https://github.com/jeffersongoncalves/laravel-go-ahrefs/releases)
[![Tests](https://img.shields.io/github/actions/workflow/status/jeffersongoncalves/laravel-go-ahrefs/tests.yml?branch=main&label=tests&style=flat-square)](https://github.com/jeffersongoncalves/laravel-go-ahrefs/actions/workflows/tests.yml)
[![License](https://img.shields.io/github/license/jeffersongoncalves/laravel-go-ahrefs?style=flat-square)](LICENSE.md)

Ahrefs API v3 client for [Laravel for Go](https://go.laravel.com): Site Explorer (domain rating, backlinks, referring domains, organic keywords, top pages) and Keywords Explorer (overview, matching terms, SERP overview).

Go port of [jeffersongoncalves/laravel-ahrefs](https://github.com/jeffersongoncalves/laravel-ahrefs). A refused call is a `*ahrefs.APIError` (the body's `error` or `message`, the status and the whole body) instead of a `null`.

> Laravel for Go is in beta (0.x). This module follows it and may break with it until 1.0.

## Installation

```bash
go get github.com/jeffersongoncalves/laravel-go-ahrefs
```

```go
import "github.com/jeffersongoncalves/laravel-go-ahrefs"

laravel.Options{
	Packages: []laravel.Package{ahrefs.New()},
}
```

## Configuration

| Env | Default | Meaning |
|---|---|---|
| `AHREFS_API_KEY` | | Sent as a bearer token |
| `AHREFS_BASE_URL` | `https://api.ahrefs.com/v3` | API base URL |

## Usage

Empty options (`""`, `0`) aren't sent.

```go
a := ahrefs.From(r)

dr, err := a.DomainRating(r, "laravel.com")
a.Backlinks(r, "laravel.com", ahrefs.Options{Mode: "domain", Limit: 50})
a.RefDomains(r, "laravel.com", ahrefs.Options{})
a.OrganicKeywords(r, "laravel.com", ahrefs.Options{Country: "us"})
a.TopPages(r, "laravel.com", ahrefs.Options{Country: "br", Limit: 10})

a.KeywordOverview(r, []string{"laravel", "go"}, "us")
a.KeywordSuggestions(r, "laravel", "us", 20)
a.SERPOverview(r, "laravel", "")

// Anything else
result, err := a.Get(r, "/site-explorer/metrics", url.Values{"target": {"laravel.com"}})
```

## Testing

```bash
go test ./...
```

## License

The MIT License (MIT). See [LICENSE](LICENSE.md).
