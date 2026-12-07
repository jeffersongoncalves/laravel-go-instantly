![Laravel Go Instantly](banners/laravel-go-instantly.png)

# Laravel Go Instantly

[![Release](https://img.shields.io/github/v/release/jeffersongoncalves/laravel-go-instantly?style=flat-square)](https://github.com/jeffersongoncalves/laravel-go-instantly/releases)
[![Tests](https://img.shields.io/github/actions/workflow/status/jeffersongoncalves/laravel-go-instantly/tests.yml?branch=main&label=tests&style=flat-square)](https://github.com/jeffersongoncalves/laravel-go-instantly/actions/workflows/tests.yml)
[![License](https://img.shields.io/github/license/jeffersongoncalves/laravel-go-instantly?style=flat-square)](LICENSE.md)

[Instantly.ai](https://developer.instantly.ai) API v1 client for [Laravel for Go](https://go.laravel.com): campaigns, leads, sending accounts and warmup, campaign analytics and the blocklist.

Go port of [jeffersongoncalves/laravel-instantly](https://github.com/jeffersongoncalves/laravel-instantly).

> Laravel for Go is in beta (0.x). This module follows it and may break with it until 1.0.

## Installation

```bash
go get github.com/jeffersongoncalves/laravel-go-instantly
```

```go
import "github.com/jeffersongoncalves/laravel-go-instantly"

laravel.Options{
	Packages: []laravel.Package{instantly.New()},
}
```

| Env | Default | |
|---|---|---|
| `INSTANTLY_API_KEY` | | API key, sent as `api_key` (query on GET, body on POST) |
| `INSTANTLY_BASE_URL` | `https://api.instantly.ai/api/v1` | |

## Usage

```go
in := instantly.From(ctx)

in.Campaigns(ctx, instantly.Page{Limit: 10, Skip: 0}) // zero fields are not sent
in.Campaign(ctx, "c1")
in.CampaignStatus(ctx, "c1")
in.LaunchCampaign(ctx, "c1")
in.PauseCampaign(ctx, "c1")

in.Leads(ctx, "c1", instantly.Page{})
in.AddLead(ctx, "c1", map[string]any{"email": "ann@acme.com", "first_name": "Ann", "company_name": "Acme"})
in.LeadStatus(ctx, "c1", "ann@acme.com")
in.DeleteLead(ctx, "c1", "ann@acme.com")

in.Accounts(ctx, instantly.Page{})
in.AccountStatus(ctx, "sales@acme.com")
in.WarmupStatus(ctx, "sales@acme.com")

in.CampaignSummary(ctx, "c1", "2026-11-01", "") // empty dates are not sent
in.CampaignSteps(ctx, "c1", "", "")
in.AccountCount(ctx, "2026-11-01", "2026-11-30")

in.Blocklist(ctx)
in.Block(ctx, "spam@example.com", "example.org")
```

Results are the decoded JSON body. Errors come back as `error`: `ErrMissingEmail` or `ErrNoEntries` (nothing sent), `*APIError` with Instantly's message, the status and the body, or the HTTP error. `in.Get` and `in.Post` call any other endpoint with the key added. `instantly.WithConfig(cfg)` builds a client without the env.

## Testing

```bash
go test ./...
```

## License

The MIT License (MIT). See [LICENSE](LICENSE.md).
