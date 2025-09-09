package api_test

import (
	"context"
	"encoding/json"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"1337b04rd/internal/adapters/api"
)

// helper: create test server returning given response and status
func newTestServer(t *testing.T, status int, body interface{}) *httptest.Server {
	t.Helper()

	return httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(status)
		if body != nil {
			json.NewEncoder(w).Encode(body)
		}
	}))
}

func TestGetTotalCharacters(t *testing.T) {
	resp := api.CharacterResponse{}
	resp.Info.Count = 100

	ts := newTestServer(t, http.StatusOK, resp)
	defer ts.Close()

	client := api.NewRickMortyClient(slog.Default())
	ctx := context.Background()

	// call makeRequestWithRetry directly to target our server
	var gotResp api.CharacterResponse
	err := client.MakeRequestWithRetry(ctx, ts.URL, &gotResp)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if gotResp.Info.Count != 100 {
		t.Errorf("expected 100, got %d", gotResp.Info.Count)
	}
}

func TestGetUniqueIdentity_AllUsed(t *testing.T) {
	client := api.NewRickMortyClient(slog.Default())
	client.Characters = []api.Character{
		{ID: 1, Name: "Rick", Image: "rick.png"},
	}
	client.LastFetch = time.Now()
	client.CacheTTL = time.Hour

	used := map[string]bool{"rick.png": true}

	identity, err := client.GetUniqueIdentity(context.Background(), used)
	if err != nil {
		t.Errorf("unexpected error: %v", err)
	}
	if identity == nil {
		t.Fatal("expected identity, got nil")
	}
}

func TestHealth_OK(t *testing.T) {
	resp := api.CharacterResponse{}
	resp.Info.Count = 1

	ts := newTestServer(t, http.StatusOK, resp)
	defer ts.Close()

	client := api.NewRickMortyClient(slog.Default())
	ctx := context.Background()

	// direct retry call
	err := client.MakeRequestWithRetry(ctx, ts.URL, &resp)
	if err != nil {
		t.Errorf("unexpected error: %v", err)
	}
}
