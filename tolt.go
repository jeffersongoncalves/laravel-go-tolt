// Package tolt is a Tolt affiliate API client for Laravel for Go: programs, partners,
// customers, clicks, links, commissions, transactions and promotion codes.
package tolt

import (
	"context"
	"encoding/json"
	"fmt"
	"net/url"
	"strings"

	laravel "go.laravel.com"
	"go.laravel.com/httpclient"
)

// Object is a JSON object.
type Object = map[string]any

// Config holds the package settings, read from TOLT_* env vars.
type Config struct {
	APIKey    string // TOLT_API_KEY, sent as a bearer token
	ProgramID string // TOLT_PROGRAM_ID, added to list queries and new partners when missing
	BaseURL   string // TOLT_BASE_URL, default https://api.tolt.com/v1
}

// DefaultConfig is the config without env vars.
func DefaultConfig() Config {
	return Config{BaseURL: "https://api.tolt.com/v1"}
}

// APIError is a non-2xx answer: the body's message, error or error.message, else the body,
// else a generic text.
type APIError struct {
	Status  int
	Message string
}

func (e *APIError) Error() string {
	return fmt.Sprintf("tolt API error (%d): %s", e.Status, e.Message)
}

// Tolt is the package and the client.
type Tolt struct {
	configure []func(cfg *Config)
	config    Config
}

// New returns the package. Configure functions run after the env is read.
func New(configure ...func(cfg *Config)) *Tolt {
	return &Tolt{configure: configure}
}

// WithConfig returns a client for cfg, without the package's env reading.
func WithConfig(cfg Config) *Tolt {
	return &Tolt{config: cfg}
}

// Register reads TOLT_* and installs the client.
func (t *Tolt) Register(app *laravel.Registrar) error {
	env := app.Env()
	cfg := DefaultConfig()
	cfg.APIKey = env.String("TOLT_API_KEY", "")
	cfg.ProgramID = env.String("TOLT_PROGRAM_ID", "")
	cfg.BaseURL = env.String("TOLT_BASE_URL", cfg.BaseURL)
	for _, configure := range t.configure {
		configure(&cfg)
	}
	t.config = cfg
	app.Services(t)
	return nil
}

// From returns the Tolt installed on ctx's application.
func From(ctx context.Context) *Tolt {
	return laravel.ServicesOf[*Tolt](ctx)
}

func errorMessage(body []byte, status int) string {
	var data Object
	if json.Unmarshal(body, &data) == nil {
		for _, key := range []string{"message", "error"} {
			if text, ok := data[key].(string); ok {
				return text
			}
		}
		if nested, ok := data["error"].(Object); ok {
			if text, ok := nested["message"].(string); ok {
				return text
			}
		}
	}
	if len(body) > 0 {
		return string(body)
	}
	return fmt.Sprintf("Tolt API request failed with status %d.", status)
}

func (t *Tolt) call(ctx context.Context, method, uri string, query url.Values, body any) (any, error) {
	client := httpclient.BaseURL(strings.TrimRight(t.config.BaseURL, "/")).
		Token(t.config.APIKey).
		AcceptJSON()
	if len(query) > 0 {
		client = client.Query(query)
	}
	if body != nil {
		client = client.JSON(body)
	}
	res, err := client.Send(ctx, method, uri)
	if err != nil {
		return nil, err
	}
	if res.Failed() {
		return nil, &APIError{Status: res.Status, Message: errorMessage(res.Body, res.Status)}
	}
	var decoded any
	_ = json.Unmarshal(res.Body, &decoded)
	if decoded == nil {
		decoded = Object{}
	}
	return decoded, nil
}

// Resource is CRUD on one Tolt collection.
type Resource struct {
	client *Tolt
	path   string
	// partners: the program id also goes on created objects.
	programOnCreate bool
}

func (r Resource) item(id string) string { return r.path + "/" + url.PathEscape(id) }

// List gets the collection; the configured program id is added when query has none.
func (r Resource) List(ctx context.Context, query url.Values) (any, error) {
	if query == nil {
		query = url.Values{}
	}
	if query.Get("program_id") == "" && r.client.config.ProgramID != "" {
		query.Set("program_id", r.client.config.ProgramID)
	}
	return r.client.call(ctx, "GET", r.path, query, nil)
}

// Find gets one object.
func (r Resource) Find(ctx context.Context, id string) (any, error) {
	return r.client.call(ctx, "GET", r.item(id), nil, nil)
}

// Create posts a new object.
func (r Resource) Create(ctx context.Context, data Object) (any, error) {
	if data == nil {
		data = Object{}
	}
	if _, set := data["program_id"]; r.programOnCreate && !set && r.client.config.ProgramID != "" {
		data["program_id"] = r.client.config.ProgramID
	}
	return r.client.call(ctx, "POST", r.path, nil, data)
}

// Update puts new fields on one object.
func (r Resource) Update(ctx context.Context, id string, data Object) (any, error) {
	return r.client.call(ctx, "PUT", r.item(id), nil, data)
}

// Delete deletes one object.
func (r Resource) Delete(ctx context.Context, id string) (any, error) {
	return r.client.call(ctx, "DELETE", r.item(id), nil, nil)
}

// Partners is /partners; Create adds the program id too.
func (t *Tolt) Partners() Resource { return Resource{t, "/partners", true} }

// Customers is /customers.
func (t *Tolt) Customers() Resource { return Resource{t, "/customers", false} }

// Links is /links.
func (t *Tolt) Links() Resource { return Resource{t, "/links", false} }

// Commissions is /commissions.
func (t *Tolt) Commissions() Resource { return Resource{t, "/commissions", false} }

// Transactions is /transactions.
func (t *Tolt) Transactions() Resource { return Resource{t, "/transactions", false} }

// PromotionCodes is /promotion-codes.
func (t *Tolt) PromotionCodes() Resource { return Resource{t, "/promotion-codes", false} }

// ListPrograms gets /programs.
func (t *Tolt) ListPrograms(ctx context.Context) (any, error) {
	return t.call(ctx, "GET", "/programs", nil, nil)
}

// CreateClick posts /clicks.
func (t *Tolt) CreateClick(ctx context.Context, data Object) (any, error) {
	return t.call(ctx, "POST", "/clicks", nil, data)
}

// RefundTransaction puts /transactions/{id}/refund.
func (t *Tolt) RefundTransaction(ctx context.Context, id string) (any, error) {
	return t.call(ctx, "PUT", t.Transactions().item(id)+"/refund", nil, nil)
}
