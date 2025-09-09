package handlers_test

import (
	"context"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"1337b04rd/config"
	"1337b04rd/internal/adapters/handlers"
	"1337b04rd/internal/domain"
)

func TestNewSessionMiddleware(t *testing.T) {
	logger := slog.Default()
	cfg := &config.SessionConfig{CookieName: "sid", MaxAge: 3600}

	m := handlers.NewSessionMiddleware(nil, nil, cfg, logger)
	if m == nil {
		t.Fatal("expected non-nil middleware")
	}
	if m == nil {
		t.Fatal("expected non-nil middleware")
	}
	if m2 := handlers.NewSessionMiddleware(nil, nil, cfg, logger); m2 == nil {
		t.Fatal("expected middleware with valid config")
	}
}

func TestGetDisplayName(t *testing.T) {
	s1 := &domain.Session{UserName: "rick", CustomName: ""}
	if got := handlers.GetDisplayName(s1); got != "rick" {
		t.Errorf("expected rick, got %s", got)
	}

	s2 := &domain.Session{UserName: "rick", CustomName: "morty"}
	if got := handlers.GetDisplayName(s2); got != "morty" {
		t.Errorf("expected morty, got %s", got)
	}
}

func TestGenerateSessionToken(t *testing.T) {
	token, err := handlers.GenerateSessionToken()
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(token) != 64 {
		t.Errorf("expected token length 64, got %d", len(token))
	}
}

func TestSetSessionCookie(t *testing.T) {
	cfg := &config.SessionConfig{
		CookieName: "sid",
		MaxAge:     100,
		Secure:     true,
		HTTPOnly:   true,
	}
	m := handlers.NewSessionMiddleware(nil, nil, cfg, slog.Default())

	rr := httptest.NewRecorder()
	m.SetSessionCookie(rr, "abc123")

	cookies := rr.Result().Cookies()
	if len(cookies) == 0 {
		t.Fatal("expected cookie to be set")
	}

	c := cookies[0]
	if c.Name != "sid" || c.Value != "abc123" {
		t.Errorf("unexpected cookie values: %+v", c)
	}
	if !c.HttpOnly || !c.Secure {
		t.Errorf("expected secure, httponly cookie, got %+v", c)
	}
}

func TestResponseWriter(t *testing.T) {
	rr := httptest.NewRecorder()
	w := &handlers.ResponseWriter{ResponseWriter: rr, StatusCode: 200}

	w.WriteHeader(http.StatusTeapot)
	if w.StatusCode != http.StatusTeapot {
		t.Errorf("expected status 418, got %d", w.StatusCode)
	}
}

func TestGetSessionFromContext(t *testing.T) {
	session := &domain.Session{Token: "abc"}
	ctx := context.WithValue(context.Background(), handlers.SessionContextKey, session)

	s, ok := handlers.GetSessionFromContext(ctx)
	if !ok {
		t.Fatal("expected session in context")
	}
	if s.Token != "abc" {
		t.Errorf("expected token abc, got %s", s.Token)
	}
}

func TestGetUserFromContext(t *testing.T) {
	user := &domain.UserIdentity{Name: "summer"}
	ctx := context.WithValue(context.Background(), handlers.UserContextKey, user)

	u, ok := handlers.GetUserFromContext(ctx)
	if !ok {
		t.Fatal("expected user in context")
	}
	if u.Name != "summer" {
		t.Errorf("expected summer, got %s", u.Name)
	}
}

func TestLoggingMiddleware(t *testing.T) {
	logger := slog.Default()
	h := handlers.LoggingMiddleware(logger)(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
	}))
	rr := httptest.NewRecorder()
	req := httptest.NewRequest("GET", "/test", nil)

	h.ServeHTTP(rr, req)

	if rr.Result().StatusCode != http.StatusOK {
		t.Errorf("expected 200, got %d", rr.Result().StatusCode)
	}
}

func TestRecoveryMiddleware(t *testing.T) {
	logger := slog.Default()
	h := handlers.RecoveryMiddleware(logger)(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		panic("boom")
	}))

	rr := httptest.NewRecorder()
	req := httptest.NewRequest("GET", "/panic", nil)

	h.ServeHTTP(rr, req)

	if rr.Result().StatusCode != http.StatusInternalServerError {
		t.Errorf("expected 500, got %d", rr.Result().StatusCode)
	}
}

func TestSessionExpiryCheck(t *testing.T) {
	// expired session
	expired := &domain.Session{
		Token:     "abc",
		UserName:  "rick",
		ExpiresAt: time.Now().Add(-time.Hour),
	}
	if !time.Now().After(expired.ExpiresAt) {
		t.Error("expected session to be expired")
	}
}
