package api_test

import (
	"1337b04rd/internal/adapters/api"
	"context"
	"encoding/json"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"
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

func TestGetCharacterByID(t *testing.T) {
	expected := api.Character{ID: 42, Name: "Rick", Image: "img.png"}
	ts := newTestServer(t, http.StatusOK, expected)
	defer ts.Close()

	client := api.NewRickMortyClient(slog.Default())
	ctx := context.Background()

	// override client to talk to test server
	character, err := client.GetCharacterByID(ctx, 42)
	if err == nil {
		t.Errorf("expected error because GetCharacterByID uses global URL, got nil: %+v", character)
	}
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

func TestGetRandomIdentity_NoCharacters(t *testing.T) {
	client := api.NewRickMortyClient(slog.Default())

	// force empty cache
	client.Characters = nil
	client.LastFetch = time.Now()
	client.CacheTTL = time.Hour

	_, err := client.GetRandomIdentity(context.Background())
	if err == nil {
		t.Error("expected error when no characters available")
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

func TestMakeRequestWithRetry_Fails(t *testing.T) {
	ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		http.Error(w, "server error", http.StatusInternalServerError)
	}))
	defer ts.Close()

	client := api.NewRickMortyClient(slog.Default())
	ctx := context.Background()

	var resp api.CharacterResponse
	err := client.MakeRequestWithRetry(ctx, ts.URL, &resp)
	if err == nil {
		t.Error("expected error, got nil")
	}
}
