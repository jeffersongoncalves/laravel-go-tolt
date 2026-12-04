package tolt_test

import (
	"encoding/json"
	"errors"
	"net/url"
	"testing"

	laravel "go.laravel.com"
	"go.laravel.com/httpclienttest"
	"go.laravel.com/laraveltest"

	tolt "github.com/jeffersongoncalves/laravel-go-tolt"
)

func newApp(t *testing.T) *laraveltest.Client {
	t.Helper()
	return laraveltest.New(t, laravel.Options{Packages: []laravel.Package{tolt.New()}},
		laraveltest.Env(map[string]string{"TOLT_API_KEY": "secret", "TOLT_PROGRAM_ID": "prg_1"}))
}

func TestProgramIDIsAddedWhenMissing(t *testing.T) {
	client := newApp(t)
	fake := httpclienttest.New(client).Respond("*", httpclienttest.JSON(map[string]any{"data": []any{}}))
	tl := tolt.From(client.Context())
	ctx := client.Context()

	if _, err := tl.Partners().List(ctx, nil); err != nil {
		t.Fatal(err)
	}
	if _, err := tl.Links().List(ctx, url.Values{"program_id": {"prg_2"}}); err != nil {
		t.Fatal(err)
	}
	if _, err := tl.Partners().Create(ctx, tolt.Object{"email": "ada@acme.com"}); err != nil {
		t.Fatal(err)
	}
	if _, err := tl.Customers().Create(ctx, tolt.Object{"email": "bob@acme.com"}); err != nil {
		t.Fatal(err)
	}
	if _, err := tl.RefundTransaction(ctx, "tx 1"); err != nil {
		t.Fatal(err)
	}

	base := "https://api.tolt.com/v1"
	fake.AssertSent(func(req *httpclienttest.Request) bool {
		return req.Method == "GET" && req.URL == base+"/partners?program_id=prg_1" &&
			req.HasHeader("Authorization", "Bearer secret")
	})
	fake.AssertSent(func(req *httpclienttest.Request) bool {
		return req.URL == base+"/links?program_id=prg_2"
	})
	body := func(req *httpclienttest.Request) map[string]any {
		var data map[string]any
		_ = json.Unmarshal(req.Body, &data)
		return data
	}
	fake.AssertSent(func(req *httpclienttest.Request) bool {
		return req.Method == "POST" && req.URL == base+"/partners" && body(req)["program_id"] == "prg_1"
	})
	fake.AssertSent(func(req *httpclienttest.Request) bool {
		_, set := body(req)["program_id"]
		return req.Method == "POST" && req.URL == base+"/customers" && !set
	})
	fake.AssertSent(func(req *httpclienttest.Request) bool {
		return req.Method == "PUT" && req.URL == base+"/transactions/tx%201/refund"
	})
}

func TestErrorMessages(t *testing.T) {
	client := newApp(t)
	httpclienttest.New(client).
		Respond("*/partners/p1", httpclienttest.JSON(map[string]any{"error": map[string]any{"message": "Partner not found"}}).WithStatus(404)).
		Respond("*/programs", httpclienttest.Text("").WithStatus(500))
	tl := tolt.From(client.Context())

	var apiErr *tolt.APIError
	_, err := tl.Partners().Find(client.Context(), "p1")
	if !errors.As(err, &apiErr) || apiErr.Status != 404 || apiErr.Message != "Partner not found" {
		t.Errorf("err = %v", err)
	}
	_, err = tl.ListPrograms(client.Context())
	if !errors.As(err, &apiErr) || apiErr.Message != "Tolt API request failed with status 500." {
		t.Errorf("err = %v", err)
	}
}
