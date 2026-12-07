package ahrefs_test

import (
	"errors"
	"testing"

	laravel "go.laravel.com"
	"go.laravel.com/httpclienttest"
	"go.laravel.com/laraveltest"

	"github.com/jeffersongoncalves/laravel-go-ahrefs"
)

func newApp(t *testing.T) (*laraveltest.Client, *httpclienttest.Fake) {
	t.Helper()
	client := laraveltest.New(t, laravel.Options{Packages: []laravel.Package{ahrefs.New()}}, laraveltest.Env(map[string]string{
		"AHREFS_API_KEY": "key",
	}))
	return client, httpclienttest.New(client)
}

func TestBuildsQueries(t *testing.T) {
	client, fake := newApp(t)
	fake.Respond("*", httpclienttest.JSON(map[string]any{"domain_rating": map[string]any{"domain_rating": 91}}))
	ctx := client.Context()
	a := ahrefs.From(ctx)
	dr, err := a.DomainRating(ctx, "laravel.com")
	if err != nil || dr["domain_rating"].(map[string]any)["domain_rating"] != float64(91) {
		t.Fatalf("dr = %v %v", dr, err)
	}
	if _, err := a.Backlinks(ctx, "laravel.com", ahrefs.Options{Mode: "domain", Country: "us", Limit: 5}); err != nil {
		t.Fatal(err)
	}
	if _, err := a.TopPages(ctx, "laravel.com", ahrefs.Options{Country: "br"}); err != nil {
		t.Fatal(err)
	}
	if _, err := a.KeywordOverview(ctx, []string{"laravel", "go"}, "us"); err != nil {
		t.Fatal(err)
	}

	sent := fake.Sent()
	want := []string{
		"https://api.ahrefs.com/v3/site-explorer/domain-rating?target=laravel.com",
		"https://api.ahrefs.com/v3/site-explorer/backlinks?limit=5&mode=domain&target=laravel.com",
		"https://api.ahrefs.com/v3/site-explorer/top-pages?country=br&target=laravel.com",
		"https://api.ahrefs.com/v3/keywords-explorer/overview?country=us&keywords=laravel%2Cgo",
	}
	for i, u := range want {
		if sent[i].URL != u {
			t.Errorf("sent[%d] = %s, want %s", i, sent[i].URL, u)
		}
	}
	if sent[0].Header.Get("Authorization") != "Bearer key" {
		t.Errorf("auth = %q", sent[0].Header.Get("Authorization"))
	}
}

func TestReportsErrors(t *testing.T) {
	client, fake := newApp(t)
	fake.Respond("*", httpclienttest.JSON(map[string]any{"error": "Insufficient plan"}).WithStatus(403))
	ctx := client.Context()
	var apiErr *ahrefs.APIError
	if _, err := ahrefs.From(ctx).SERPOverview(ctx, "laravel", ""); !errors.As(err, &apiErr) || apiErr.Status != 403 || apiErr.Message != "Insufficient plan" {
		t.Errorf("serp = %v", err)
	}
}
