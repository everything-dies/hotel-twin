package main

import (
	"bytes"
	"context"
	"crypto/rand"
	"crypto/rsa"
	"encoding/base64"
	"encoding/json"
	"fmt"
	"log/slog"
	"math/big"
	"net"
	"net/http"
	"net/http/httptest"
	"os"
	"strconv"
	"strings"
	"sync"
	"sync/atomic"
	"time"

	"github.com/everything-dies/mechanization-takes-command/platform"
	"github.com/golang-jwt/jwt/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

const (
	standalonePubSubProject = "standalone"
	standaloneFlagsPath     = "/app/flags"
)

func isStandalone() bool {
	v := strings.TrimSpace(strings.ToLower(os.Getenv("HOTEL_TWIN_STANDALONE")))
	return v == "1" || v == "true" || v == "yes"
}

// prepareStandalone starts a loopback HTTP server (serving /.well-known/jwks.json,
// /oauth/token, and an audit receiver) and fills unset SC_* defaults so the
// 229-endpoint showcase boots cleanly against PostgreSQL 17 without external
// Kafka, GCP Pub/Sub, or IdP infrastructure. Any explicitly set SC_* variable
// takes precedence.
func prepareStandalone(ctx context.Context) (*standaloneSigner, func(context.Context) error, error) {
	signer, err := newStandaloneSigner()
	if err != nil {
		return nil, nil, err
	}

	baseURL, shutdown, err := startStandaloneLoopback(ctx, signer)
	if err != nil {
		return nil, nil, err
	}
	if err := applyStandaloneDefaults(baseURL); err != nil {
		_ = shutdown(context.Background())
		return nil, nil, err
	}
	slog.Info("standalone showcase mode enabled", "loopback", baseURL)
	return signer, shutdown, nil
}

func startStandaloneLoopback(ctx context.Context, signer *standaloneSigner) (string, func(context.Context) error, error) {
	var lc net.ListenConfig
	ln, err := lc.Listen(ctx, "tcp", "127.0.0.1:0")
	if err != nil {
		return "", nil, fmt.Errorf("listen standalone loopback: %w", err)
	}

	mux := http.NewServeMux()
	mux.HandleFunc("GET /.well-known/jwks.json", func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write(signer.JWKS())
	})
	mux.HandleFunc("POST /oauth/token", func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"access_token":"standalone-demo-token","token_type":"Bearer","expires_in":3600}`))
	})
	mux.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		slog.Info("standalone loopback audit received", "method", r.Method, "path", r.URL.Path)
		w.WriteHeader(http.StatusAccepted)
	})

	srv := &http.Server{
		Handler:           mux,
		ReadHeaderTimeout: 5 * time.Second,
	}
	go func() {
		if serveErr := srv.Serve(ln); serveErr != nil && serveErr != http.ErrServerClosed {
			slog.Warn("standalone loopback server stopped", "error", serveErr)
		}
	}()

	baseURL := "http://" + ln.Addr().String()
	return baseURL, srv.Shutdown, nil
}

func applyStandaloneDefaults(loopbackURL string) error {
	servicesJSON, err := json.Marshal(map[string]string{"hotel-audit": loopbackURL})
	if err != nil {
		return err
	}

	flagsURL := "file://" + standaloneFlagsPath
	bucketsJSON, err := json.Marshal(map[string]map[string]string{
		"flags":     {"url": flagsURL, "scope": "region"},
		"results":   {"url": "mem://", "scope": "tenant"},
		"defaults":  {"url": "mem://", "scope": "region"},
		"imports":   {"url": "mem://", "scope": "tenant"},
		"templates": {"url": "mem://", "scope": "tenant"},
	})
	if err != nil {
		return err
	}

	intervalsJSON, err := json.Marshal(map[string]string{
		"retainSent":                 "24h",
		"alertAfter":                 "1h",
		"alertEvery":                 "1h",
		"flags":                      "60s",
		"allotments.sweep":           "5m",
		"meal-packages.sweep":        "5m",
		"meal-packages.poll":         "5m",
		"group-booking-blocks.sweep": "5m",
	})
	if err != nil {
		return err
	}

	defaults := [][2]string{
		{"SC_HOST_NAME", "hotel-twin"},
		{"SC_LISTEN_ADDR", ":8080"},
		{"SC_OPS_ADDR", ":9090"},
		{"SC_REGION", "eu"},
		{"SC_ENVIRONMENT", "prod"},
		{"SC_JOB_TIMEOUT", "30s"},
		{"SC_SHUTDOWN_TIMEOUT", "15s"},
		{"SC_DRAIN_DELAY", "5s"},
		{"SC_JWKS_URL", loopbackURL + "/.well-known/jwks.json"},
		{"SC_JWT_ISSUER", "hotel-twin-standalone"},
		{"SC_JWT_AUDIENCE", "hotel-twin"},
		{"SC_PUSH_JWKS_URL", loopbackURL + "/.well-known/jwks.json"},
		{"SC_PUSH_ISSUER", "hotel-twin-standalone"},
		{"SC_PUSH_AUDIENCE", "hotel-twin"},
		{"SC_PUSH_ORIGINS", "hotel-twin"},
		{"SC_SERVICES", string(servicesJSON)},
		{"SC_CLIENT_ID", "standalone"},
		{"SC_CLIENT_SECRET", "standalone"},
		{"SC_TOKEN_URL", loopbackURL + "/oauth/token"},
		{"SC_PUBSUB_PROJECT", standalonePubSubProject},
		{"SC_DEAD_LETTER_TOPIC", "standalone-dlq"},
		{"SC_PARTNERS", "{}"},
		{"SC_BUCKETS", string(bucketsJSON)},
		{"SC_INTERVALS", string(intervalsJSON)},
	}

	for _, kv := range defaults {
		if strings.TrimSpace(os.Getenv(kv[0])) == "" {
			if err := os.Setenv(kv[0], kv[1]); err != nil {
				return fmt.Errorf("set default %s: %w", kv[0], err)
			}
		}
	}
	return nil
}

type standaloneQueue struct{}

func (standaloneQueue) Exists(context.Context, string) (bool, error) { return true, nil }

func (standaloneQueue) Publish(_ context.Context, topic string, msg platform.Message) error {
	slog.Info("standalone queue publish", "topic", topic, "messageId", msg.ID)
	return nil
}

func (standaloneQueue) DeadLetter(_ context.Context, msg platform.Message, reason string) error {
	slog.Warn("standalone queue dead-letter", "topic", msg.Topic, "messageId", msg.ID, "reason", reason)
	return nil
}

func (standaloneQueue) Run(ctx context.Context, _ map[string]platform.Subscription) error {
	<-ctx.Done()
	return nil
}

func (standaloneQueue) Close(context.Context) error { return nil }

type standaloneSink struct {
	kind  string
	topic string
}

func (s standaloneSink) Send(_ context.Context, event platform.Outbound, _ platform.Delivery) error {
	slog.Info("standalone outbox sink delivered", "kind", s.kind, "topic", s.topic, "eventId", event.ID)
	return nil
}

type standaloneSigner struct {
	PrivateKey *rsa.PrivateKey
	PublicKey  *rsa.PublicKey
	KeyID      string
}

func newStandaloneSigner() (*standaloneSigner, error) {
	key, err := rsa.GenerateKey(rand.Reader, 2048)
	if err != nil {
		return nil, err
	}
	return &standaloneSigner{
		PrivateKey: key,
		PublicKey:  &key.PublicKey,
		KeyID:      "standalone-canary-1",
	}, nil
}

func (s *standaloneSigner) JWKS() []byte {
	n := base64.RawURLEncoding.EncodeToString(s.PublicKey.N.Bytes())
	e := base64.RawURLEncoding.EncodeToString(big.NewInt(int64(s.PublicKey.E)).Bytes())
	res := map[string]any{
		"keys": []map[string]any{
			{
				"kty": "RSA",
				"alg": "RS256",
				"use": "sig",
				"kid": s.KeyID,
				"n":   n,
				"e":   e,
			},
		},
	}
	b, _ := json.Marshal(res)
	return b
}

func (s *standaloneSigner) signToken(tenant string, amr []string, authTime time.Time) (string, error) {
	now := time.Now()
	issuer := os.Getenv("SC_JWT_ISSUER")
	if issuer == "" {
		issuer = "hotel-twin-standalone"
	}
	audience := os.Getenv("SC_JWT_AUDIENCE")
	if audience == "" {
		audience = "hotel-twin"
	}

	claims := jwt.MapClaims{
		"iss":           issuer,
		"aud":           []string{audience},
		"sub":           "synthetic-canary",
		"sid":           "canary-session",
		"tenant":        tenant,
		"tenant_grants": map[string][]string{tenant: {"read", "write"}},
		"amr":           amr,
		"auth_time":     authTime.Unix(),
		"iat":           now.Unix(),
		"exp":           now.Add(60 * time.Second).Unix(),
	}

	token := jwt.NewWithClaims(jwt.SigningMethodRS256, claims)
	token.Header["kid"] = s.KeyID
	return token.SignedString(s.PrivateKey)
}

func standaloneCanaryMiddleware(next http.Handler, dbPool *atomic.Pointer[pgxpool.Pool], signer *standaloneSigner, cooldown time.Duration) http.Handler {
	var mu sync.Mutex
	var lastCall time.Time

	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/demo/canary" {
			next.ServeHTTP(w, r)
			return
		}

		origin := r.Header.Get("Origin")
		if origin == "https://hotel-twin.everything-dies.org" || strings.HasPrefix(origin, "http://localhost") || strings.HasPrefix(origin, "http://127.0.0.1") {
			w.Header().Set("Access-Control-Allow-Origin", origin)
			w.Header().Set("Vary", "Origin")
			w.Header().Set("Access-Control-Allow-Methods", "GET, POST, OPTIONS")
			w.Header().Set("Access-Control-Allow-Headers", "Content-Type")
		}

		if r.Method == http.MethodOptions {
			w.WriteHeader(http.StatusNoContent)
			return
		}

		if r.Method == http.MethodGet {
			w.Header().Set("Content-Type", "application/json")
			mu.Lock()
			elapsed := time.Since(lastCall)
			retryAfter := 0
			ready := true
			if elapsed < cooldown {
				retryAfter = int((cooldown - elapsed).Seconds())
				ready = false
			}
			mu.Unlock()
			_ = json.NewEncoder(w).Encode(map[string]any{
				"synthetic":           true,
				"cooldown_seconds":    int(cooldown.Seconds()),
				"ready":               ready,
				"retry_after_seconds": retryAfter,
				"grafana_url":         "https://gigantickiwi470.grafana.net/public-dashboards/8a53cc365f2f4bb59703e37ed8bcdeb9",
			})
			return
		}

		if r.Method != http.MethodPost {
			http.Error(w, "Method Not Allowed", http.StatusMethodNotAllowed)
			return
		}

		mu.Lock()
		elapsed := time.Since(lastCall)
		if elapsed < cooldown {
			retryAfter := int((cooldown - elapsed).Seconds())
			if retryAfter < 1 {
				retryAfter = 1
			}
			mu.Unlock()
			w.Header().Set("Retry-After", strconv.Itoa(retryAfter))
			w.Header().Set("Content-Type", "application/json")
			w.WriteHeader(http.StatusTooManyRequests)
			_ = json.NewEncoder(w).Encode(map[string]any{
				"error":               "cooldown_active",
				"retry_after_seconds": retryAfter,
			})
			return
		}
		lastCall = time.Now()
		mu.Unlock()

		w.Header().Set("Content-Type", "application/json")

		if dbPool != nil {
			pool := dbPool.Load()
			if pool != nil {
				if _, execErr := pool.Exec(r.Context(), "INSERT INTO public.tenants (id, name, region) VALUES ('demo-canary', 'Demo Canary', 'eu') ON CONFLICT (id) DO NOTHING"); execErr != nil {
					slog.Warn("canary ensure demo-canary tenant failed", "error", execErr)
				}
			}
		}

		now := time.Now()
		normalToken, _ := signer.signToken("demo-canary", []string{"pwd"}, now)
		staleMFAToken, _ := signer.signToken("demo-canary", []string{"pwd"}, now.Add(-2*time.Hour))

		startTime := time.Now()
		var countsMu sync.Mutex
		statusCounts := map[string]int{"200": 0, "401": 0, "403": 0}

		recordReq := func(req *http.Request) {
			rec := httptest.NewRecorder()
			next.ServeHTTP(rec, req)
			countsMu.Lock()
			key := strconv.Itoa(rec.Code)
			statusCounts[key]++
			countsMu.Unlock()
		}

		var wg sync.WaitGroup

		// 15 real GET /api/v1/brands/demo-canary/currencies with normalToken
		for range 15 {
			wg.Add(1)
			go func() {
				defer wg.Done()
				req := httptest.NewRequestWithContext(r.Context(), http.MethodGet, "/api/v1/brands/demo-canary/currencies", nil)
				req.Header.Set("Authorization", "Bearer "+normalToken)
				recordReq(req)
			}()
		}

		// 120 concurrent (bounded worker pool of 8 goroutines) POST /api/v1/brands/demo-canary/impressions
		impressionsCh := make(chan int, 120)
		for i := range 120 {
			impressionsCh <- i
		}
		close(impressionsCh)

		for range 8 {
			wg.Add(1)
			go func() {
				defer wg.Done()
				for i := range impressionsCh {
					body := `{"listingId":"canary-listing-` + strconv.Itoa(i%6) + `","views":1}`
					req := httptest.NewRequestWithContext(r.Context(), http.MethodPost, "/api/v1/brands/demo-canary/impressions", strings.NewReader(body))
					req.Header.Set("Authorization", "Bearer "+normalToken)
					req.Header.Set("Content-Type", "application/json")
					recordReq(req)
				}
			}()
		}

		// 3 intentional PUT /api/v1/brands/demo-canary/resort-levies/canary-levy with staleMFAToken
		for range 3 {
			wg.Add(1)
			go func() {
				defer wg.Done()
				req := httptest.NewRequestWithContext(r.Context(), http.MethodPut, "/api/v1/brands/demo-canary/resort-levies/canary-levy", bytes.NewReader([]byte(`{}`)))
				req.Header.Set("Authorization", "Bearer "+staleMFAToken)
				req.Header.Set("Content-Type", "application/json")
				recordReq(req)
			}()
		}

		// 2 intentional unauthenticated GET /api/v1/brands/demo-canary/currencies
		for range 2 {
			wg.Add(1)
			go func() {
				defer wg.Done()
				req := httptest.NewRequestWithContext(r.Context(), http.MethodGet, "/api/v1/brands/demo-canary/currencies", nil)
				recordReq(req)
			}()
		}

		wg.Wait()
		duration := time.Since(startTime)

		_ = json.NewEncoder(w).Encode(map[string]any{
			"synthetic":             true,
			"tenant":                "demo-canary",
			"total_requests":        140,
			"coalesced_impressions": 120,
			"status_counts":         statusCounts,
			"duration_ms":           duration.Milliseconds(),
			"cooldown_seconds":      int(cooldown.Seconds()),
			"grafana_url":           "https://gigantickiwi470.grafana.net/public-dashboards/8a53cc365f2f4bb59703e37ed8bcdeb9",
		})
	})
}
