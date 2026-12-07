// Package instantly is an Instantly.ai API v1 client for Laravel for Go: campaigns, leads, sending
// accounts and warmup, campaign analytics and the blocklist.
package instantly

import (
	"cmp"
	"context"
	"errors"
	"fmt"
	"net/http"
	"net/url"
	"strconv"
	"strings"

	laravel "go.laravel.com"
	"go.laravel.com/httpclient"
)

// Config is the client config, read from INSTANTLY_* env vars.
type Config struct {
	// APIKey (INSTANTLY_API_KEY) is sent as api_key: in the query on GET, in the body on POST.
	APIKey string
	// BaseURL (INSTANTLY_BASE_URL), default https://api.instantly.ai/api/v1.
	BaseURL string
}

// DefaultConfig is the config without env vars.
func DefaultConfig() Config {
	return Config{BaseURL: "https://api.instantly.ai/api/v1"}
}

var (
	// ErrMissingEmail is returned, before sending anything, when a lead has no email.
	ErrMissingEmail = errors.New(`The "email" key is required.`)
	// ErrNoEntries is returned, before sending anything, when Block gets no entries.
	ErrNoEntries = errors.New(`The "entries" array must not be empty.`)
)

// APIError is a call Instantly refused: its message, error or first error title, the HTTP status
// and the whole body.
type APIError struct {
	Status  int
	Message string
	Body    map[string]any
}

func (e *APIError) Error() string { return e.Message }

// Page is paging; zero fields are not sent.
type Page struct {
	Limit, Skip int
}

func (p Page) query() url.Values {
	q := url.Values{}
	if p.Limit > 0 {
		q.Set("limit", strconv.Itoa(p.Limit))
	}
	if p.Skip > 0 {
		q.Set("skip", strconv.Itoa(p.Skip))
	}
	return q
}

// Client is the package and the client.
type Client struct {
	configure []func(cfg *Config)
	config    Config
}

// New returns the package. configure runs after the env vars.
func New(configure ...func(cfg *Config)) *Client {
	c := &Client{configure: configure, config: DefaultConfig()}
	for _, f := range configure {
		f(&c.config)
	}
	return c
}

// WithConfig returns a client for cfg, without the package's env reading.
func WithConfig(cfg Config) *Client { return &Client{config: cfg} }

// Register reads INSTANTLY_* and installs the client.
func (c *Client) Register(app *laravel.Registrar) error {
	env := app.Env()
	cfg := DefaultConfig()
	cfg.APIKey = env.String("INSTANTLY_API_KEY", "")
	cfg.BaseURL = cmp.Or(env.String("INSTANTLY_BASE_URL", ""), cfg.BaseURL)
	for _, f := range c.configure {
		f(&cfg)
	}
	c.config = cfg
	app.Services(c)
	return nil
}

// From resolves the registered client.
func From(ctx context.Context) *Client { return laravel.ServicesOf[*Client](ctx) }

func (c *Client) send(ctx context.Context, req *httpclient.Client, method, path string) (map[string]any, error) {
	res, err := req.Send(ctx, method, path)
	if err != nil {
		return nil, err
	}
	data, _ := res.JSON[map[string]any]()
	if res.Failed() {
		message := fmt.Sprintf("Instantly API error (HTTP %d).", res.Status)
		if m, ok := data["message"].(string); ok {
			message = m
		} else if m, ok := data["error"].(string); ok {
			message = m
		} else if errs, ok := data["errors"].([]any); ok && len(errs) > 0 {
			if first, ok := errs[0].(map[string]any); ok {
				if m, ok := first["title"].(string); ok {
					message = m
				}
			}
		}
		return nil, &APIError{Status: res.Status, Message: message, Body: data}
	}
	return data, nil
}

func (c *Client) base() *httpclient.Client {
	return httpclient.BaseURL(strings.TrimRight(c.config.BaseURL, "/")).AcceptJSON()
}

// Get calls any GET endpoint; the API key is added to query.
func (c *Client) Get(ctx context.Context, path string, query url.Values) (map[string]any, error) {
	q := url.Values{"api_key": {c.config.APIKey}}
	for k, v := range query {
		q[k] = v
	}
	return c.send(ctx, c.base().Query(q), http.MethodGet, path)
}

// Post calls any POST endpoint; the API key is added to body.
func (c *Client) Post(ctx context.Context, path string, body map[string]any) (map[string]any, error) {
	b := map[string]any{"api_key": c.config.APIKey}
	for k, v := range body {
		b[k] = v
	}
	return c.send(ctx, c.base().JSON(b), http.MethodPost, path)
}

// Campaigns lists the campaigns.
func (c *Client) Campaigns(ctx context.Context, page Page) (map[string]any, error) {
	return c.Get(ctx, "/campaign/list", page.query())
}

func (c *Client) Campaign(ctx context.Context, campaignID string) (map[string]any, error) {
	return c.Get(ctx, "/campaign/get", url.Values{"campaign_id": {campaignID}})
}

func (c *Client) CampaignStatus(ctx context.Context, campaignID string) (map[string]any, error) {
	return c.Get(ctx, "/campaign/get/status", url.Values{"campaign_id": {campaignID}})
}

func (c *Client) LaunchCampaign(ctx context.Context, campaignID string) (map[string]any, error) {
	return c.Post(ctx, "/campaign/launch", map[string]any{"campaign_id": campaignID})
}

func (c *Client) PauseCampaign(ctx context.Context, campaignID string) (map[string]any, error) {
	return c.Post(ctx, "/campaign/pause", map[string]any{"campaign_id": campaignID})
}

// Leads lists the leads of a campaign.
func (c *Client) Leads(ctx context.Context, campaignID string, page Page) (map[string]any, error) {
	q := page.query()
	q.Set("campaign_id", campaignID)
	return c.Get(ctx, "/lead/get", q)
}

// AddLead adds a lead to a campaign; lead needs "email", e.g. {"email", "first_name", "company_name"}.
func (c *Client) AddLead(ctx context.Context, campaignID string, lead map[string]any) (map[string]any, error) {
	if email, _ := lead["email"].(string); email == "" {
		return nil, ErrMissingEmail
	}
	return c.Post(ctx, "/lead/add", map[string]any{"campaign_id": campaignID, "leads": []any{lead}})
}

func (c *Client) DeleteLead(ctx context.Context, campaignID, email string) (map[string]any, error) {
	return c.Post(ctx, "/lead/delete", map[string]any{"campaign_id": campaignID, "delete_list": []string{email}})
}

func (c *Client) LeadStatus(ctx context.Context, campaignID, email string) (map[string]any, error) {
	return c.Get(ctx, "/lead/get/status", url.Values{"campaign_id": {campaignID}, "email": {email}})
}

// Accounts lists the sending accounts.
func (c *Client) Accounts(ctx context.Context, page Page) (map[string]any, error) {
	return c.Get(ctx, "/account/list", page.query())
}

func (c *Client) AccountStatus(ctx context.Context, email string) (map[string]any, error) {
	return c.Get(ctx, "/account/get/status", url.Values{"email": {email}})
}

func (c *Client) WarmupStatus(ctx context.Context, email string) (map[string]any, error) {
	return c.Get(ctx, "/account/get/warmup", url.Values{"email": {email}})
}

func dated(campaignID, startDate, endDate string) map[string]any {
	body := map[string]any{"campaign_id": campaignID}
	if startDate != "" {
		body["start_date"] = startDate
	}
	if endDate != "" {
		body["end_date"] = endDate
	}
	return body
}

// CampaignSummary returns campaign totals; dates are YYYY-MM-DD, empty ones are not sent.
func (c *Client) CampaignSummary(ctx context.Context, campaignID, startDate, endDate string) (map[string]any, error) {
	return c.Post(ctx, "/analytics/campaign/summary", dated(campaignID, startDate, endDate))
}

// CampaignSteps returns per-step campaign stats.
func (c *Client) CampaignSteps(ctx context.Context, campaignID, startDate, endDate string) (map[string]any, error) {
	return c.Post(ctx, "/analytics/campaign/step", dated(campaignID, startDate, endDate))
}

// AccountCount returns campaign counts for the whole account.
func (c *Client) AccountCount(ctx context.Context, startDate, endDate string) (map[string]any, error) {
	return c.Post(ctx, "/analytics/campaign/count", map[string]any{"start_date": startDate, "end_date": endDate})
}

func (c *Client) Blocklist(ctx context.Context) (map[string]any, error) {
	return c.Get(ctx, "/blocklist", nil)
}

// Block adds emails or domains to the blocklist.
func (c *Client) Block(ctx context.Context, entries ...string) (map[string]any, error) {
	if len(entries) == 0 {
		return nil, ErrNoEntries
	}
	return c.Post(ctx, "/blocklist/add", map[string]any{"entries": entries})
}
