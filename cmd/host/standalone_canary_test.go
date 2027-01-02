package main

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	"github.com/everything-dies/mechanization-takes-command/platform/jwtauth"
	"github.com/jackc/pgx/v5/pgxpool"
)

func TestStandaloneLoopbackJWKSAndTokenVerify(t *testing.T) {
	signer, err := newStandaloneSigner()
	if err != nil {
		t.Fatal(err)
	}
	ctx := t.Context()
	baseURL, shutdown, err := startStandaloneLoopback(ctx, signer)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = shutdown(context.Background()) })

	t.Setenv("SC_JWKS_URL", baseURL+"/.well-known/jwks.json")
	t.Setenv("SC_JWT_ISSUER", "hotel-twin-standalone")
	t.Setenv("SC_JWT_AUDIENCE", "hotel-twin")

	tokens, err := jwtauth.New(ctx, baseURL+"/.well-known/jwks.json", "hotel-twin-standalone", "hotel-twin")
	if err != nil {
		t.Fatal(err)
	}

	authTime := time.Now().Add(-5 * time.Minute).Truncate(time.Second)
	tokenStr, err := signer.signToken("test-tenant", []string{"pwd"}, authTime)
	if err != nil {
		t.Fatal(err)
	}

	identity, err := tokens.Verify(ctx, tokenStr)
	if err != nil {
		t.Fatal(err)
	}

	if identity.Tenant != "test-tenant" {
		t.Errorf("expected tenant test-tenant, got %s", identity.Tenant)
	}
	if !identity.AuthTime.Equal(authTime) {
		t.Errorf("expected auth time %v, got %v", authTime, identity.AuthTime)
	}
}

func TestStandaloneCanaryBurstAndCooldown(t *testing.T) {
	signer, err := newStandaloneSigner()
	if err != nil {
		t.Fatal(err)
	}

	var dummyPool atomic.Pointer[pgxpool.Pool]

	fakeNext := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if strings.HasPrefix(r.URL.Path, "/api/v1/brands/demo-canary/currencies") {
			if r.Header.Get("Authorization") != "" {
				w.WriteHeader(http.StatusOK)
			} else {
				w.WriteHeader(http.StatusUnauthorized)
			}
			return
		}
		if strings.HasPrefix(r.URL.Path, "/api/v1/brands/demo-canary/impressions") {
			w.WriteHeader(http.StatusOK)
			return
		}
		if strings.HasPrefix(r.URL.Path, "/api/v1/brands/demo-canary/resort-levies/") {
			w.WriteHeader(http.StatusForbidden)
			return
		}
		w.WriteHeader(http.StatusNotFound)
	})

	handler := standaloneCanaryMiddleware(fakeNext, &dummyPool, signer, 5*time.Second)

	// OPTIONS preflight — allowed origin
	reqOpts := httptest.NewRequestWithContext(t.Context(), http.MethodOptions, "/demo/canary", nil)
	reqOpts.Header.Set("Origin", "https://hotel-twin.everything-dies.org")
	recOpts := httptest.NewRecorder()
	handler.ServeHTTP(recOpts, reqOpts)
	if recOpts.Code != http.StatusNoContent {
		t.Errorf("expected 204 for OPTIONS, got %d", recOpts.Code)
	}
	if recOpts.Header().Get("Access-Control-Allow-Origin") != "https://hotel-twin.everything-dies.org" {
		t.Errorf("expected CORS header")
	}

	// OPTIONS preflight — disallowed origin must not get ACAO
	reqEvil := httptest.NewRequestWithContext(t.Context(), http.MethodOptions, "/demo/canary", nil)
	reqEvil.Header.Set("Origin", "https://evil.example")
	recEvil := httptest.NewRecorder()
	handler.ServeHTTP(recEvil, reqEvil)
	if recEvil.Header().Get("Access-Control-Allow-Origin") != "" {
		t.Errorf("unexpected CORS header for disallowed origin: %q", recEvil.Header().Get("Access-Control-Allow-Origin"))
	}

	// First POST - should execute burst
	reqPost1 := httptest.NewRequestWithContext(t.Context(), http.MethodPost, "/demo/canary", nil)
	recPost1 := httptest.NewRecorder()
	handler.ServeHTTP(recPost1, reqPost1)
	if recPost1.Code != http.StatusOK {
		t.Errorf("expected 200 for first POST, got %d", recPost1.Code)
	}

	var res1 map[string]any
	if err := json.Unmarshal(recPost1.Body.Bytes(), &res1); err != nil {
		t.Fatal(err)
	}
	counts := res1["status_counts"].(map[string]any)
	if int(counts["200"].(float64)) != 135 { // 15 + 120 = 135
		t.Errorf("expected 135 200s, got %v", counts["200"])
	}
	if int(counts["401"].(float64)) != 2 {
		t.Errorf("expected 2 401s, got %v", counts["401"])
	}
	if int(counts["403"].(float64)) != 3 {
		t.Errorf("expected 3 403s, got %v", counts["403"])
	}
	if int(res1["total_requests"].(float64)) != 140 {
		t.Errorf("expected 140 total requests")
	}

	// Second POST immediately - should hit cooldown
	reqPost2 := httptest.NewRequestWithContext(t.Context(), http.MethodPost, "/demo/canary", nil)
	recPost2 := httptest.NewRecorder()
	handler.ServeHTTP(recPost2, reqPost2)
	if recPost2.Code != http.StatusTooManyRequests {
		t.Errorf("expected 429 for second POST, got %d", recPost2.Code)
	}
	if recPost2.Header().Get("Retry-After") == "" {
		t.Errorf("expected Retry-After header")
	}
}
