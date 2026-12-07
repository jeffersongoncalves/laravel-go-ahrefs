// Package ahrefs is an Ahrefs API v3 client for Laravel for Go: Site Explorer (domain rating,
// backlinks, referring domains, organic keywords, top pages) and Keywords Explorer (overview,
// matching terms, SERP overview).
package ahrefs

import (
	"context"
	"encoding/json"
	"fmt"
	"net/url"
	"strconv"
	"strings"

	laravel "go.laravel.com"
	"go.laravel.com/httpclient"
)

// APIError is a refused call: error (or message), the HTTP status and the whole JSON body.
type APIError struct {
	Status  int
	Message string
	Body    map[string]any
}

func (e *APIError) Error() string { return "ahrefs: " + e.Message }

// Result is an API answer.
type Result = map[string]any

// Config holds the package settings.
type Config struct {
	// Token is AHREFS_API_KEY, sent as a bearer token.
	Token string
	// BaseURL is AHREFS_BASE_URL, default https://api.ahrefs.com/v3.
	BaseURL string
}

// DefaultConfig is the config without env vars.
func DefaultConfig() Config { return Config{BaseURL: "https://api.ahrefs.com/v3"} }

// Options are the optional filters shared by the calls; empty fields aren't sent.
type Options struct {
	// Mode is exact, prefix, domain or subdomains.
	Mode string
	// Country is a two-letter country code.
	Country string
	Limit   int
}

// Ahrefs is the API client.
type Ahrefs struct {
	configure []func(cfg *Config)
	config    Config
}

// New returns the package. configure runs after the env vars.
func New(configure ...func(cfg *Config)) *Ahrefs {
	cfg := DefaultConfig()
	for _, c := range configure {
		c(&cfg)
	}
	return &Ahrefs{configure: configure, config: cfg}
}

// WithConfig returns a client for cfg (for use without registering the package).
func WithConfig(cfg Config) *Ahrefs { return &Ahrefs{config: cfg} }

// Register reads AHREFS_*.
func (a *Ahrefs) Register(app *laravel.Registrar) error {
	env := app.Env()
	cfg := DefaultConfig()
	cfg.Token = env.String("AHREFS_API_KEY", "")
	cfg.BaseURL = env.String("AHREFS_BASE_URL", cfg.BaseURL)
	for _, c := range a.configure {
		c(&cfg)
	}
	a.config = cfg
	app.Services(a)
	return nil
}

// From resolves the registered service.
func From(ctx context.Context) *Ahrefs { return laravel.ServicesOf[*Ahrefs](ctx) }

// Get calls any endpoint; empty query values are left out.
func (a *Ahrefs) Get(ctx context.Context, endpoint string, query url.Values) (Result, error) {
	clean := url.Values{}
	for k, v := range query {
		if len(v) > 0 && v[0] != "" {
			clean[k] = v
		}
	}
	res, err := httpclient.BaseURL(strings.TrimRight(a.config.BaseURL, "/")).
		Token(a.config.Token).
		AcceptJSON().
		Query(clean).
		Get(ctx, endpoint)
	if err != nil {
		return nil, err
	}
	var body Result
	_ = json.Unmarshal(res.Body, &body)
	if res.Failed() {
		e := &APIError{Status: res.Status, Message: fmt.Sprintf("Ahrefs API error (HTTP %d).", res.Status), Body: body}
		if m, ok := body["error"].(string); ok {
			e.Message = m
		} else if m, ok := body["message"].(string); ok {
			e.Message = m
		}
		return nil, e
	}
	return body, nil
}

func limit(n int) string {
	if n == 0 {
		return ""
	}
	return strconv.Itoa(n)
}

func (a *Ahrefs) site(ctx context.Context, endpoint, target string, o Options, country bool) (Result, error) {
	q := url.Values{"target": {target}, "mode": {o.Mode}, "limit": {limit(o.Limit)}}
	if country {
		q.Set("country", o.Country)
	}
	return a.Get(ctx, endpoint, q)
}

// DomainRating returns a target's domain rating.
func (a *Ahrefs) DomainRating(ctx context.Context, target string) (Result, error) {
	return a.Get(ctx, "/site-explorer/domain-rating", url.Values{"target": {target}})
}

// Backlinks lists backlinks; uses Mode and Limit.
func (a *Ahrefs) Backlinks(ctx context.Context, target string, o Options) (Result, error) {
	return a.site(ctx, "/site-explorer/backlinks", target, o, false)
}

// RefDomains lists referring domains; uses Mode and Limit.
func (a *Ahrefs) RefDomains(ctx context.Context, target string, o Options) (Result, error) {
	return a.site(ctx, "/site-explorer/refdomains", target, o, false)
}

// OrganicKeywords lists organic keywords; uses Mode, Country and Limit.
func (a *Ahrefs) OrganicKeywords(ctx context.Context, target string, o Options) (Result, error) {
	return a.site(ctx, "/site-explorer/organic-keywords", target, o, true)
}

// TopPages lists top pages; uses Mode, Country and Limit.
func (a *Ahrefs) TopPages(ctx context.Context, target string, o Options) (Result, error) {
	return a.site(ctx, "/site-explorer/top-pages", target, o, true)
}

// KeywordOverview returns metrics for keywords ("" country for none).
func (a *Ahrefs) KeywordOverview(ctx context.Context, keywords []string, country string) (Result, error) {
	return a.Get(ctx, "/keywords-explorer/overview", url.Values{"keywords": {strings.Join(keywords, ",")}, "country": {country}})
}

// KeywordSuggestions returns matching terms for a keyword (0 limit for the API default).
func (a *Ahrefs) KeywordSuggestions(ctx context.Context, keyword, country string, n int) (Result, error) {
	return a.Get(ctx, "/keywords-explorer/matching-terms", url.Values{"keyword": {keyword}, "country": {country}, "limit": {limit(n)}})
}

// SERPOverview returns a keyword's SERP.
func (a *Ahrefs) SERPOverview(ctx context.Context, keyword, country string) (Result, error) {
	return a.Get(ctx, "/keywords-explorer/serp-overview", url.Values{"keyword": {keyword}, "country": {country}})
}
