package integration

import (
	"context"
	"crypto/ecdsa"
	"crypto/elliptic"
	"crypto/rand"
	"encoding/base64"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"example.com/hotel-twin/service"
	"example.com/hotel-twin/store/migrations"
	"github.com/everything-dies/mechanization-takes-command/platform"
	"github.com/everything-dies/mechanization-takes-command/platform/blobfiles"
	"github.com/everything-dies/mechanization-takes-command/platform/cloudevents"
	"github.com/everything-dies/mechanization-takes-command/platform/fake"
	"github.com/everything-dies/mechanization-takes-command/platform/postgres"
	"github.com/everything-dies/mechanization-takes-command/platform/storetest"
	"github.com/golang-jwt/jwt/v5"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/riverqueue/river"
	"gocloud.dev/blob"
	"gocloud.dev/blob/memblob"
	"golang.org/x/oauth2"
)

type hotel struct {
	t          *testing.T
	http       http.Handler
	admin      *pgxpool.Pool
	store      platform.Store
	files      platform.Files
	pushToken  string
	partnerKey string
}

func pushProtocol(t *testing.T) (platform.PushProtocol, string) {
	t.Helper()
	key, err := ecdsa.GenerateKey(elliptic.P256(), rand.Reader)
	if err != nil {
		t.Fatal(err)
	}
	issuer := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		encode := base64.RawURLEncoding.EncodeToString
		platform.WriteJSON(w, 200, map[string][]map[string]string{"keys": {{
			"kty": "EC", "crv": "P-256", "kid": "feed", "use": "sig", "alg": "ES256",
			"x": encode(key.X.FillBytes(make([]byte, 32))), "y": encode(key.Y.FillBytes(make([]byte, 32))),
		}}})
	}))
	t.Cleanup(issuer.Close)
	protocol, err := cloudevents.New(t.Context(), issuer.URL+"/jwks", issuer.URL, "feed", []string{"hotel.example"})
	if err != nil {
		t.Fatal(err)
	}
	signed := jwt.NewWithClaims(jwt.SigningMethodES256, jwt.MapClaims{"iss": issuer.URL, "aud": "feed", "sub": "feed", "exp": time.Now().Add(time.Hour).Unix()})
	signed.Header["kid"] = "feed"
	token, err := signed.SignedString(key)
	if err != nil {
		t.Fatal(err)
	}
	return protocol, token
}

func startHotel(t *testing.T, outside http.Handler, configure ...func(*platform.Dependencies)) hotel {
	t.Helper()
	ctx := t.Context()
	pool := storetest.New(t, `INSERT INTO public.tenants (id,region,name) VALUES
        ('a','eu-central','A'), ('b','eu-central','B')`)
	deployment := platform.Deployment{Region: "eu-central", Intervals: map[string]time.Duration{
		"allotments.sweep": time.Hour, "group-booking-blocks.sweep": time.Hour,
		"meal-packages.poll": time.Second, "meal-packages.sweep": time.Hour,
	}}
	if outside != nil {
		server := httptest.NewServer(outside)
		t.Cleanup(server.Close)
		deployment.Services = map[string]string{"plan-sync": server.URL, "quote-engine": server.URL, "meal-package-engine": server.URL}
	}
	protocol, token := pushProtocol(t)
	partnerKey := rand.Text() + rand.Text()
	store := postgres.New(pool, postgres.WithMigrations(migrations.Files))
	deps := platform.Dependencies{
		Deployment: deployment, Tenants: postgres.NewTenants(pool, deployment),
		Store: store, Clock: platform.WallClock{}, Logger: &fake.Logger{}, Flags: hotelFlags(t),
		Credentials: platform.FixedCredentials(&oauth2.Token{AccessToken: "hotel"}),
		Jobs:        postgres.NewWorkerJobs(pool, river.Config{TestOnly: true, LeaderElectionDisabled: true}),
		Files: blobfiles.New(
			map[string]*blob.Bucket{
				"results":   memblob.OpenBucket(nil),
				"imports":   memblob.OpenBucket(nil),
				"templates": memblob.OpenBucket(nil),
				"defaults":  memblob.OpenBucket(nil),
			},
			map[string]string{
				"results":   "tenant",
				"imports":   "tenant",
				"templates": "tenant",
				"defaults":  "region",
			},
		), Deliveries: store,
		Operations: postgres.Operations{}, Flows: postgres.Flows{}, Schedules: postgres.NewScheduleStore(pool),
		Queue: &fake.Queue{Topics: map[string]bool{"allotment.completed": true}}, PushProtocols: map[string]platform.PushProtocol{"cloudevents": protocol},
		Partners: fake.Partners{"group-booking-partner": {ID: "group-booking-partner", Tenant: "a", Grants: map[string][]string{"a": {"write"}}, Secrets: []string{partnerKey}, Active: true},
			"portal": {ID: "portal", Tenant: "a", Grants: map[string][]string{"a": {"write"}}, Secrets: []string{partnerKey}, Active: true}},
		Tokens: fake.Tokens{
			"a":      {UserID: "alice", Tenant: "a", Grants: map[string][]string{"a": {"write"}}},
			"b":      {UserID: "bob", Tenant: "b", Grants: map[string][]string{"b": {"write"}}},
			"admin":  {UserID: "admin", Roles: []string{"franchise-admin"}},
			"reader": {UserID: "reader", Tenant: "a", Grants: map[string][]string{"a": {"read"}}},
		},
	}
	for _, setup := range configure {
		setup(&deps)
	}
	instance, err := service.NewService(deps)
	if err != nil {
		t.Fatal(err)
	}
	if err := instance.Start(ctx); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		if err := instance.Stop(context.WithoutCancel(ctx)); err != nil {
			t.Error(err)
		}
	})
	return hotel{t: t, http: instance.HTTP, admin: storetest.Admin(t, pool), store: store, files: deps.Files, pushToken: token, partnerKey: partnerKey}
}

func (h hotel) send(req *http.Request, want int) *httptest.ResponseRecorder {
	h.t.Helper()
	resp := httptest.NewRecorder()
	h.http.ServeHTTP(resp, req)
	if resp.Code != want {
		h.t.Fatalf("%s %s: got %d, want %d: %s", req.Method, req.URL.Path, resp.Code, want, resp.Body)
	}
	return resp
}

func (h hotel) request(token, method, path, body, key string, want int) *httptest.ResponseRecorder {
	h.t.Helper()
	req := httptest.NewRequestWithContext(h.t.Context(), method, path, strings.NewReader(body))
	req.Header.Set("Authorization", "Bearer "+token)
	req.Header.Set("Content-Type", "application/json")
	if key != "" {
		req.Header.Set("Idempotency-Key", key)
	}
	return h.send(req, want)
}

func (h hotel) check(query string, args ...any) {
	h.t.Helper()
	var ok bool
	if err := h.admin.QueryRow(h.t.Context(), query, args...).Scan(&ok); err != nil || !ok {
		h.t.Fatalf("failed database assertion %s: %v", query, err)
	}
}

func (h hotel) seed(sql string) {
	h.t.Helper()
	if _, err := h.admin.Exec(h.t.Context(), sql); err != nil {
		h.t.Fatal(err)
	}
}
