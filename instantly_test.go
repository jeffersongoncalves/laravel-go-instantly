package instantly_test

import (
	"errors"
	"reflect"
	"testing"

	laravel "go.laravel.com"
	"go.laravel.com/httpclienttest"
	"go.laravel.com/laraveltest"

	"github.com/jeffersongoncalves/laravel-go-instantly"
)

func client() *instantly.Client {
	cfg := instantly.DefaultConfig()
	cfg.APIKey = "key"
	return instantly.WithConfig(cfg)
}

func TestCallsTheAPI(t *testing.T) {
	app := laraveltest.New(t, laravel.Options{Packages: []laravel.Package{instantly.New()}})
	http := httpclienttest.New(app).Respond("*", httpclienttest.JSON(map[string]any{"status": "success"}))
	ctx := app.Context()
	c := client()

	if _, err := c.Campaigns(ctx, instantly.Page{Limit: 10}); err != nil {
		t.Fatal(err)
	}
	if _, err := c.AddLead(ctx, "c1", map[string]any{"email": "ann@acme.com", "first_name": "Ann"}); err != nil {
		t.Fatal(err)
	}
	if _, err := c.CampaignSummary(ctx, "c1", "2026-11-01", ""); err != nil {
		t.Fatal(err)
	}

	sent := http.Sent()
	if sent[0].URL != "https://api.instantly.ai/api/v1/campaign/list?api_key=key&limit=10" {
		t.Errorf("sent[0] = %s", sent[0].URL)
	}
	lead, _ := sent[1].JSON[map[string]any]()
	if !reflect.DeepEqual(lead, map[string]any{"campaign_id": "c1", "leads": []any{map[string]any{"email": "ann@acme.com", "first_name": "Ann"}}, "api_key": "key"}) {
		t.Errorf("lead = %v", lead)
	}
	summary, _ := sent[2].JSON[map[string]any]()
	if !reflect.DeepEqual(summary, map[string]any{"campaign_id": "c1", "start_date": "2026-11-01", "api_key": "key"}) {
		t.Errorf("summary = %v", summary)
	}
}

func TestErrors(t *testing.T) {
	app := laraveltest.New(t, laravel.Options{})
	httpclienttest.New(app).Respond("*", httpclienttest.JSON(map[string]any{"error": "Invalid API key"}).WithStatus(401))
	ctx := app.Context()
	c := client()

	if _, err := c.Block(ctx); !errors.Is(err, instantly.ErrNoEntries) {
		t.Errorf("err = %v", err)
	}
	if _, err := c.AddLead(ctx, "c1", map[string]any{"first_name": "Ann"}); !errors.Is(err, instantly.ErrMissingEmail) {
		t.Errorf("err = %v", err)
	}
	_, err := c.Blocklist(ctx)
	var api *instantly.APIError
	if !errors.As(err, &api) || api.Status != 401 || api.Message != "Invalid API key" {
		t.Errorf("err = %v", err)
	}
}
