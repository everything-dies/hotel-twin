package main

import (
	"context"
	"encoding/json"
	"fmt"
	"log/slog"
	"net"
	"net/http"
	"os"
	"strings"
	"time"

	"github.com/everything-dies/mechanization-takes-command/platform"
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
func prepareStandalone(ctx context.Context) (func(context.Context) error, error) {
	baseURL, shutdown, err := startStandaloneLoopback(ctx)
	if err != nil {
		return nil, err
	}
	if err := applyStandaloneDefaults(baseURL); err != nil {
		_ = shutdown(context.Background())
		return nil, err
	}
	slog.Info("standalone showcase mode enabled", "loopback", baseURL)
	return shutdown, nil
}

func startStandaloneLoopback(ctx context.Context) (string, func(context.Context) error, error) {
	var lc net.ListenConfig
	ln, err := lc.Listen(ctx, "tcp", "127.0.0.1:0")
	if err != nil {
		return "", nil, fmt.Errorf("listen standalone loopback: %w", err)
	}

	mux := http.NewServeMux()
	mux.HandleFunc("GET /.well-known/jwks.json", func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"keys":[]}`))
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
