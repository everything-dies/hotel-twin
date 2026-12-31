package integration

import (
	"bufio"
	"bytes"
	"context"
	"encoding/json"
	"io"
	"net/http"
	"net/http/cookiejar"
	"net/http/httptest"
	"os"
	"os/exec"
	"strings"
	"testing"
	"time"

	"github.com/coder/websocket"
	"github.com/everything-dies/mechanization-takes-command/platform"
	"github.com/everything-dies/mechanization-takes-command/platform/fake"
	auth "github.com/everything-dies/mtc-auth"
	"github.com/everything-dies/mtc-auth/devidp"
	graphql "github.com/everything-dies/mtc-graphql"
	realtime "github.com/everything-dies/mtc-realtime"

	"github.com/everything-dies/mechanization-takes-command/platform/repro"
)

func TestShowcaseSanitizedReproBundle(t *testing.T) {
	h := startHotel(t, nil)
	req := httptest.NewRequestWithContext(t.Context(), http.MethodGet, "/api/v1/brands/a/destination-areas", nil)
	req.Header.Set("Authorization", "Bearer a")
	response := h.send(req, http.StatusOK)
	bundle, err := repro.Sanitize(repro.Bundle{
		Version: 1, Method: req.Method, Path: req.URL.Path, TraceID: "showcase",
		Request:  repro.HTTPMessage{Headers: map[string]string{"Authorization": req.Header.Get("Authorization")}, Body: []byte(`{"email":"guest@example.com"}`)},
		Response: repro.HTTPResponse{Status: response.Code, Body: response.Body.Bytes()},
	}, repro.Policy{FieldClasses: map[string]string{"email": "pii"}, PseudonymizeClasses: []string{"pii"}})
	if err != nil {
		t.Fatal(err)
	}
	if _, ok := bundle.Request.Headers["Authorization"]; ok || bytes.Contains(bundle.Request.Body, []byte("guest@example.com")) || !bytes.Contains(bundle.Request.Body, []byte("pseudo_")) {
		t.Fatalf("unsanitized bundle: %+v", bundle.Request)
	}
	handler, err := repro.NewMockHandler(bundle)
	if err != nil {
		t.Fatal(err)
	}
	replay := httptest.NewRecorder()
	handler.ServeHTTP(replay, httptest.NewRequestWithContext(t.Context(), req.Method, req.URL.Path, nil))
	if replay.Code != response.Code || !bytes.Equal(replay.Body.Bytes(), bundle.Response.Body) {
		t.Fatalf("replay: %d %s", replay.Code, replay.Body)
	}
	var fixture bytes.Buffer
	if err := repro.WriteTSFixture(&fixture, bundle); err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(fixture.String(), "createReproFetch") {
		t.Fatal("fixture missing createReproFetch")
	}
}

func TestShowcaseRealtimeTenantIsolatedStream(t *testing.T) {
	h := startHotel(t, nil)
	tokens := fake.Tokens{
		"a": {Tenant: "a", Grants: map[string][]string{"a": {"read"}}},
		"b": {Tenant: "b", Grants: map[string][]string{"b": {"read"}}},
	}
	hub := realtime.NewHub(realtime.HubConfig{BufferSize: 8})
	server := httptest.NewServer(realtime.NewGateway(realtime.GatewayConfig{Hub: hub, Tokens: tokens}).Wrap(h.http))
	t.Cleanup(func() { _ = hub.Close(context.Background()); server.Close() })
	ctx, cancel := context.WithTimeout(t.Context(), 10*time.Second)
	defer cancel()
	ws, response, dialErr := websocket.Dial(ctx, "ws"+strings.TrimPrefix(server.URL, "http")+"/realtime/ws?topic=hotel-events", &websocket.DialOptions{HTTPHeader: http.Header{"Authorization": {"Bearer a"}, "Origin": {server.URL}}})
	if response != nil && response.Body != nil {
		defer func() { _ = response.Body.Close() }()
	}
	if dialErr != nil {
		t.Fatalf("websocket: %v (%v)", dialErr, response)
	}
	defer func() { _ = ws.CloseNow() }()
	connect := func(token string) *http.Response {
		t.Helper()
		req, err := http.NewRequestWithContext(ctx, http.MethodGet, server.URL+"/realtime/events?topic=hotel-events", nil)
		if err != nil {
			t.Fatal(err)
		}
		req.Header.Set("Authorization", "Bearer "+token)
		res, err := http.DefaultClient.Do(req)
		if err != nil {
			t.Fatal(err)
		}
		if res.StatusCode != http.StatusOK {
			t.Fatalf("SSE: %d", res.StatusCode)
		}
		return res
	}
	a := connect("a")
	defer func() { _ = a.Body.Close() }()
	b := connect("b")
	defer func() { _ = b.Body.Close() }()
	sink := hub.SinkAdapter("hotel-events")
	for _, e := range []platform.Outbound{{ID: "a1", Tenant: "a", Topic: "levy.changed", Body: []byte(`{"rate":300}`)}, {ID: "b1", Tenant: "b", Topic: "levy.changed", Body: []byte(`{"rate":400}`)}} {
		if err := sink.Send(ctx, e, platform.Delivery{}); err != nil {
			t.Fatal(err)
		}
	}
	_, data, readErr := ws.Read(ctx)
	if readErr != nil {
		t.Fatal(readErr)
	}
	var event realtime.Event
	if err := json.Unmarshal(data, &event); err != nil || event.ID != "a1" || event.Tenant != "a" {
		t.Fatalf("event: %s (%v)", data, err)
	}
	read := func(res *http.Response) string {
		t.Helper()
		reader := bufio.NewReader(res.Body)
		var result strings.Builder
		for {
			line, err := reader.ReadString('\n')
			if err != nil {
				t.Fatal(err)
			}
			if line == "\n" {
				return result.String()
			}
			result.WriteString(line)
		}
	}
	if got := read(a); !strings.Contains(got, "id: a1") || strings.Contains(got, "b1") {
		t.Fatalf("A stream: %s", got)
	}
	if got := read(b); !strings.Contains(got, "id: b1") || strings.Contains(got, "a1") {
		t.Fatalf("B stream: %s", got)
	}
}

func TestShowcaseGraphQLOverHotelTwin(t *testing.T) {
	h := startHotel(t, nil, func(deps *platform.Dependencies) {
		deps.Tokens.(fake.Tokens)["a-mfa"] = platform.Identity{UserID: "alice", Tenant: "a", Grants: map[string][]string{"a": {"write"}}, AuthMethods: []string{"pwd", "otp"}, AuthTime: deps.Clock.Now()}
	})
	openapi, err := os.ReadFile("../openapi.json")
	if err != nil {
		t.Fatal(err)
	}
	cmd := exec.CommandContext(t.Context(), "go", "tool", "mtc", "-anatomy-json", "-anatomy-repo", "https://github.com/fernandocamargo/hotel-twin/blob/main", "-anatomy-trace", "Live PG 17 Trace=docs/live-pg17-trace.json")
	cmd.Dir = ".."
	anatomy, err := cmd.Output()
	if err != nil {
		t.Fatal(err)
	}
	gateway, err := graphql.NewGateway(graphql.GatewayConfig{OpenAPI: openapi, Anatomy: anatomy, SkipUnsupportedMedia: true})
	if err != nil {
		t.Fatal(err)
	}
	handler := gateway.Wrap(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Header.Get("X-Trace-Id") != "showcase-trace" || r.Header.Get("Authorization") == "" {
			t.Error("forwarded headers missing")
		}
		h.http.ServeHTTP(w, r)
	}))
	run := func(query, token string, variables map[string]any) map[string]any {
		t.Helper()
		body, err := json.Marshal(map[string]any{"query": query, "variables": variables})
		if err != nil {
			t.Fatal(err)
		}
		req := httptest.NewRequestWithContext(t.Context(), http.MethodPost, "/graphql", bytes.NewReader(body))
		req.Header.Set("Authorization", "Bearer "+token)
		req.Header.Set("X-Trace-Id", "showcase-trace")
		rec := httptest.NewRecorder()
		handler.ServeHTTP(rec, req)
		var result map[string]any
		if err := json.Unmarshal(rec.Body.Bytes(), &result); err != nil {
			t.Fatalf("GraphQL: %s (%v)", rec.Body, err)
		}
		if rec.Code != http.StatusOK {
			t.Fatalf("GraphQL: %d %v", rec.Code, result)
		}
		return result
	}
	created := run(`mutation { createResortLevy(brand:"a", input:{name:"Levy",rateBps:250,effectiveOn:"2026-01-01"}) { id } }`, "a", nil)
	data, ok := created["data"].(map[string]any)
	if !ok {
		t.Fatalf("create: %v", created)
	}
	item, ok := data["createResortLevy"].(map[string]any)
	if !ok || len(item) != 1 {
		t.Fatalf("create/pruning: %v", created)
	}
	id, ok := item["id"].(string)
	if !ok || id == "" {
		t.Fatalf("missing id: %v", created)
	}
	query := run(`query($id:String!){ showResortLevy(brand:"a",id:$id){ name } }`, "a", map[string]any{"id": id})
	queryData, ok := query["data"].(map[string]any)
	if !ok {
		t.Fatalf("query: %v", query)
	}
	shown, ok := queryData["showResortLevy"].(map[string]any)
	if !ok || len(shown) != 1 || shown["name"] != "Levy" {
		t.Fatalf("query/pruning: %v", query)
	}
	mutation := `mutation($id:String!){ changeResortLevy(brand:"a",id:$id,ifMatch:"\"1\"",input:{name:"Changed",rateBps:300,effectiveOn:"2026-06-01"}){ name } }`
	denied := run(mutation, "a", map[string]any{"id": id})
	errors, ok := denied["errors"].([]any)
	if !ok || len(errors) == 0 {
		t.Fatalf("expected challenge: %v", denied)
	}
	problem := errors[0].(map[string]any)["extensions"].(map[string]any)
	if problem["code"] != "step_up_required" {
		t.Fatalf("challenge: %v", denied)
	}
	updated := run(mutation, "a-mfa", map[string]any{"id": id})
	updatedData, ok := updated["data"].(map[string]any)
	if !ok {
		t.Fatalf("update: %v", updated)
	}
	result, ok := updatedData["changeResortLevy"].(map[string]any)
	if !ok || result["name"] != "Changed" {
		t.Fatalf("update: %v", updated)
	}
}

// showcaseTokens applies the hotel's test authorization policy to the development identity.
type showcaseTokens struct{ platform.Tokens }

func (tokens showcaseTokens) Verify(ctx context.Context, token string) (platform.Identity, error) {
	identity, err := tokens.Tokens.Verify(ctx, token)
	if err == nil && identity.Tenant == "dev" {
		identity.Grants = map[string][]string{"dev": {"write"}}
	}
	return identity, err
}

func TestShowcaseAuthBFFStepUpMFA(t *testing.T) {
	frontend := httptest.NewUnstartedServer(nil)
	base := "http://" + frontend.Listener.Addr().String()
	provider := devidp.New(devidp.Config{ClientID: "client", ClientSecret: "secret", RedirectURL: base + "/auth/callback"})
	idp := httptest.NewServer(provider)
	defer idp.Close()
	oidc, err := auth.NewOIDCClient(t.Context(), auth.OIDCConfig{Issuer: idp.URL, ClientID: "client", ClientSecret: "secret", RedirectURL: base + "/auth/callback", StepUpACRValues: "mfa"})
	if err != nil {
		t.Fatal(err)
	}
	signer, err := auth.NewSigner(nil, "hotel-auth", "hotel", "key")
	if err != nil {
		t.Fatal(err)
	}
	bff, err := auth.NewBFF(auth.BFFConfig{Store: auth.NewMemoryStore(), Signer: signer, OIDC: oidc, StateSecret: []byte("12345678901234567890123456789012"), CookieName: "sid"})
	if err != nil {
		t.Fatal(err)
	}
	h := startHotel(t, nil, func(deps *platform.Dependencies) { deps.Tokens = showcaseTokens{signer} })
	h.seed(`INSERT INTO public.tenants (id,region,name) VALUES ('dev','eu-central','Development');
 INSERT INTO public.resort_levies (tenant,id,name,rate_bps,active,updated_at) VALUES ('dev','levy','Levy',250,true,now())`)
	frontend.Config.Handler = bff.Handler(h.http)
	frontend.Start()
	defer frontend.Close()
	jar, err := cookiejar.New(nil)
	if err != nil {
		t.Fatal(err)
	}
	httpOnly := false
	client := &http.Client{Jar: jar, CheckRedirect: func(req *http.Request, via []*http.Request) error {
		for _, cookie := range req.Response.Cookies() {
			if cookie.Name == "sid" && cookie.HttpOnly {
				httpOnly = true
			}
		}
		if len(via) >= 10 {
			return http.ErrUseLastResponse
		}
		return nil
	}}
	loginReq, err := http.NewRequestWithContext(t.Context(), http.MethodGet, base+"/auth/login?return_to=/auth/session", nil)
	if err != nil {
		t.Fatal(err)
	}
	login, err := client.Do(loginReq)
	if err != nil {
		t.Fatal(err)
	}
	_ = login.Body.Close()
	if login.StatusCode != http.StatusOK || !httpOnly {
		t.Fatalf("login: %d HttpOnly=%t", login.StatusCode, httpOnly)
	}
	update := func() (int, []byte) {
		t.Helper()
		req, reqErr := http.NewRequestWithContext(t.Context(), http.MethodPut, base+"/api/v1/brands/dev/resort-levies/levy", strings.NewReader(`{"name":"Updated","rateBps":300,"effectiveOn":"2026-06-01"}`))
		if reqErr != nil {
			t.Fatal(reqErr)
		}
		req.Header.Set("Content-Type", "application/json")
		req.Header.Set("If-Match", `"1"`)
		req.Header.Set("Sec-Fetch-Site", "same-origin")
		res, doErr := client.Do(req)
		if doErr != nil {
			t.Fatal(doErr)
		}
		defer func() { _ = res.Body.Close() }()
		body, readErr := io.ReadAll(res.Body)
		if readErr != nil {
			t.Fatal(readErr)
		}
		return res.StatusCode, body
	}
	status, body := update()
	if status != http.StatusForbidden || !bytes.Contains(body, []byte(`"step_up_required"`)) {
		t.Fatalf("challenge: %d %s", status, body)
	}
	stepReq, err := http.NewRequestWithContext(t.Context(), http.MethodGet, base+"/auth/step-up?return_to=/auth/session", nil)
	if err != nil {
		t.Fatal(err)
	}
	step, err := client.Do(stepReq)
	if err != nil {
		t.Fatal(err)
	}
	_ = step.Body.Close()
	if step.StatusCode != http.StatusOK {
		t.Fatalf("step-up: %d", step.StatusCode)
	}
	status, body = update()
	if status != http.StatusOK {
		t.Fatalf("update: %d %s", status, body)
	}
}
