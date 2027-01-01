package integration

import (
	"bufio"
	"bytes"
	"context"
	"encoding/binary"
	"encoding/json"
	"io"
	"math"
	"net/http"
	"net/http/cookiejar"
	"net/http/httptest"
	"os"
	"os/exec"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/coder/websocket"
	"github.com/everything-dies/mechanization-takes-command/platform"
	"github.com/everything-dies/mechanization-takes-command/platform/fake"
	"github.com/everything-dies/mechanization-takes-command/platform/repro"
	auth "github.com/everything-dies/mtc-auth"
	"github.com/everything-dies/mtc-auth/devidp"
	graphql "github.com/everything-dies/mtc-graphql"
	mtcgrpc "github.com/everything-dies/mtc-grpc"
	realtime "github.com/everything-dies/mtc-realtime"
	"go.opentelemetry.io/otel/sdk/metric"
	"go.opentelemetry.io/otel/sdk/metric/metricdata"
	"google.golang.org/protobuf/proto"
	"google.golang.org/protobuf/reflect/protoreflect"
	"google.golang.org/protobuf/types/dynamicpb"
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

func TestShowcaseLLMTriageOutsideTx(t *testing.T) {
	h := startHotel(t, nil)

	body := `{"reviewId": "rev1", "reviewText": "I have a problem with my billing"}`
	resp := h.request("a", http.MethodPost, "/api/v1/brands/a/guest-reviews/triage", body, "k1", http.StatusAccepted)

	loc := resp.Header().Get("Location")
	if loc == "" {
		t.Fatal("expected Location header")
	}

	var state string
	for range 100 {
		res := h.request("a", http.MethodGet, loc, "", "", http.StatusOK)
		var op struct {
			State string `json:"state"`
		}
		if err := json.NewDecoder(res.Body).Decode(&op); err != nil {
			t.Fatal(err)
		}
		state = op.State
		if state == "succeeded" {
			break
		}
		time.Sleep(50 * time.Millisecond)
	}
	if state != "succeeded" {
		t.Fatalf("triage operation did not succeed: last state %q", state)
	}

	h.check(`SELECT true FROM public.guest_review_triages WHERE tenant='a' AND id='rev1' AND sentiment='negative' AND category='billing'`)

	// Verify PG 17 FORCE ROW LEVEL SECURITY through the non-superuser app pool without any WHERE clause.
	tx, err := h.pool.Begin(t.Context())
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = tx.Rollback(t.Context()) }()
	if _, err := tx.Exec(t.Context(), "SELECT set_config('app.tenant', $1, true)", "b"); err != nil {
		t.Fatal(err)
	}
	var bCount int
	if err := tx.QueryRow(t.Context(), `SELECT count(*) FROM public.guest_review_triages`).Scan(&bCount); err != nil {
		t.Fatal(err)
	}
	if bCount != 0 {
		t.Fatalf("expected 0 visible rows for tenant b under FORCE RLS, got %d", bCount)
	}
}

func TestShowcaseCoalescedImpressionsPG17(t *testing.T) {
	h := startHotel(t, nil)

	reader := metric.NewManualReader()
	provider := metric.NewMeterProvider(metric.WithReader(reader))
	reg, err := h.impressions.RegisterMetrics(provider.Meter("test"))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = reg.Unregister() })

	var wg sync.WaitGroup
	startCh := make(chan struct{})

	for range 2000 {
		wg.Add(2)
		go func() {
			defer wg.Done()
			<-startCh
			_ = h.impressions.Record(t.Context(), "a", "list1", 1)
		}()
		go func() {
			defer wg.Done()
			<-startCh
			_ = h.impressions.Record(t.Context(), "b", "list1", 1)
		}()
	}

	close(startCh)
	wg.Wait()

	h.request("a", http.MethodPost, "/api/v1/brands/a/impressions", `{"listingId":"list1", "views": 5}`, "", http.StatusOK)

	if err := h.impressions.Close(t.Context()); err != nil {
		t.Fatal(err)
	}

	readViewsAsTenant := func(tenant string) int64 {
		t.Helper()
		tx, txErr := h.pool.Begin(t.Context())
		if txErr != nil {
			t.Fatal(txErr)
		}
		defer func() { _ = tx.Rollback(t.Context()) }()
		if _, txErr := tx.Exec(t.Context(), "SELECT set_config('app.tenant', $1, true)", tenant); txErr != nil {
			t.Fatal(txErr)
		}
		var total int64
		if txErr := tx.QueryRow(t.Context(), `SELECT COALESCE(sum(views), 0) FROM public.listing_impressions`).Scan(&total); txErr != nil {
			t.Fatal(txErr)
		}
		return total
	}

	if got := readViewsAsTenant("a"); got != 2005 {
		t.Errorf("tenant a under FORCE RLS: expected 2005, got %d", got)
	}
	if got := readViewsAsTenant("b"); got != 2000 {
		t.Errorf("tenant b under FORCE RLS: expected 2000, got %d", got)
	}

	var rm metricdata.ResourceMetrics
	if err := reader.Collect(t.Context(), &rm); err != nil {
		t.Fatal(err)
	}
	var recordsTotal, flushesTotal, flushErrors int64
	for _, sm := range rm.ScopeMetrics {
		for _, m := range sm.Metrics {
			sum, ok := m.Data.(metricdata.Sum[int64])
			if !ok || len(sum.DataPoints) == 0 {
				continue
			}
			switch m.Name {
			case "mtc_coalesce_records_total":
				recordsTotal = sum.DataPoints[0].Value
			case "mtc_coalesce_flushes_total":
				flushesTotal = sum.DataPoints[0].Value
			case "mtc_coalesce_flush_errors_total":
				flushErrors = sum.DataPoints[0].Value
			}
		}
	}
	if recordsTotal != 4001 {
		t.Errorf("mtc_coalesce_records_total = %d, want 4001", recordsTotal)
	}
	if flushErrors != 0 {
		t.Errorf("mtc_coalesce_flush_errors_total = %d, want 0", flushErrors)
	}
	if flushesTotal == 0 || flushesTotal > 80 {
		t.Errorf("mtc_coalesce_flushes_total = %d, expected >50x reduction from 4001 records", flushesTotal)
	}
}

func TestShowcaseRealtimeLLMStreamStopGenerating(t *testing.T) {
	hub := realtime.NewHub(realtime.HubConfig{BufferSize: 16})
	gw := realtime.NewGateway(realtime.GatewayConfig{
		Hub:        hub,
		CancelPath: "/realtime/cancel",
		SSEPath:    "/realtime/sse",
		Tokens: fake.Tokens{
			"a": {UserID: "alice", Tenant: "a", Grants: map[string][]string{"a": {"read", "write"}}},
			"b": {UserID: "bob", Tenant: "b", Grants: map[string][]string{"b": {"read", "write"}}},
		},
	})

	server := httptest.NewServer(gw.Wrap(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(http.StatusNotFound)
	})))
	t.Cleanup(func() {
		_ = hub.Close(context.Background())
		server.Close()
	})

	ctx, cancel := context.WithTimeout(t.Context(), 10*time.Second)
	defer cancel()

	reqAStream, err := http.NewRequestWithContext(ctx, http.MethodGet, server.URL+"/realtime/sse?topic=concierge-stream-1", nil)
	if err != nil {
		t.Fatal(err)
	}
	reqAStream.Header.Set("Authorization", "Bearer a")
	resAStream, err := server.Client().Do(reqAStream)
	if err != nil {
		t.Fatal(err)
	}
	if resAStream.StatusCode != http.StatusOK {
		t.Fatalf("tenant A SSE status: %d", resAStream.StatusCode)
	}
	defer func() { _ = resAStream.Body.Close() }()

	reqBStream, err := http.NewRequestWithContext(ctx, http.MethodGet, server.URL+"/realtime/sse?topic=concierge-stream-1", nil)
	if err != nil {
		t.Fatal(err)
	}
	reqBStream.Header.Set("Authorization", "Bearer b")
	resBStream, err := server.Client().Do(reqBStream)
	if err != nil {
		t.Fatal(err)
	}
	if resBStream.StatusCode != http.StatusOK {
		t.Fatalf("tenant B SSE status: %d", resBStream.StatusCode)
	}
	defer func() { _ = resBStream.Body.Close() }()

	genCtx, stopWatch := hub.WatchCancel(ctx, "a", "concierge-stream-1")
	defer stopWatch()

	var aTokens atomic.Int32
	var bTokens atomic.Int32
	firstToken := make(chan struct{})
	var firstOnce sync.Once

	go func() {
		scanner := bufio.NewScanner(resAStream.Body)
		for scanner.Scan() {
			if strings.HasPrefix(scanner.Text(), "data:") {
				aTokens.Add(1)
				firstOnce.Do(func() { close(firstToken) })
			}
		}
	}()
	go func() {
		scanner := bufio.NewScanner(resBStream.Body)
		for scanner.Scan() {
			if strings.HasPrefix(scanner.Text(), "data:") {
				bTokens.Add(1)
			}
		}
	}()

	var emitted atomic.Int32
	emitterDone := make(chan struct{})
	go func() {
		defer close(emitterDone)
		for range 100 {
			select {
			case <-genCtx.Done():
				return
			default:
				emitted.Add(1)
				_ = hub.Publish(ctx, realtime.Event{Tenant: "a", Topic: "concierge-stream-1", Type: "token", Data: []byte(`"hello"`)})
				time.Sleep(10 * time.Millisecond)
			}
		}
	}()

	select {
	case <-firstToken:
	case <-ctx.Done():
		t.Fatal("timed out waiting for first tenant A token")
	}

	reqB, err := http.NewRequestWithContext(ctx, http.MethodPost, server.URL+"/realtime/cancel?topic=concierge-stream-1", nil)
	if err != nil {
		t.Fatal(err)
	}
	reqB.Header.Set("Authorization", "Bearer b")
	resB, err := server.Client().Do(reqB)
	if err != nil {
		t.Fatal(err)
	}
	_ = resB.Body.Close()
	if resB.StatusCode != http.StatusOK && resB.StatusCode != http.StatusNoContent && resB.StatusCode != http.StatusAccepted {
		t.Fatalf("tenant B cancel status: %d", resB.StatusCode)
	}

	time.Sleep(25 * time.Millisecond)
	if genCtx.Err() != nil {
		t.Fatal("tenant B canceled tenant A's stream")
	}

	reqA, err := http.NewRequestWithContext(ctx, http.MethodPost, server.URL+"/realtime/cancel?topic=concierge-stream-1", nil)
	if err != nil {
		t.Fatal(err)
	}
	reqA.Header.Set("Authorization", "Bearer a")
	resA, err := server.Client().Do(reqA)
	if err != nil {
		t.Fatal(err)
	}
	_ = resA.Body.Close()
	if resA.StatusCode != http.StatusOK && resA.StatusCode != http.StatusNoContent && resA.StatusCode != http.StatusAccepted {
		t.Fatalf("tenant A cancel status: %d", resA.StatusCode)
	}

	select {
	case <-genCtx.Done():
	case <-ctx.Done():
		t.Fatal("tenant A cancel did not stop generator context")
	}
	<-emitterDone

	if emitted.Load() >= 100 {
		t.Fatalf("emission did not stop early: emitted %d tokens", emitted.Load())
	}
	if aTokens.Load() == 0 {
		t.Fatal("tenant A received 0 tokens")
	}
	if bTokens.Load() > 0 {
		t.Fatalf("tenant B received %d of tenant A's tokens", bTokens.Load())
	}
}

func TestShowcaseGRPCConnectOverHotelTwin(t *testing.T) {
	h := startHotel(t, nil, func(deps *platform.Dependencies) {
		deps.Tokens.(fake.Tokens)["a-mfa"] = platform.Identity{UserID: "alice", Tenant: "a", Grants: map[string][]string{"a": {"write"}}, AuthMethods: []string{"pwd", "otp"}, AuthTime: deps.Clock.Now()}
	})
	openapi, err := os.ReadFile("../openapi.json")
	if err != nil {
		t.Fatal(err)
	}
	gw, err := mtcgrpc.NewGateway(mtcgrpc.GatewayConfig{
		OpenAPI:              openapi,
		Package:              "hotel.v1",
		ServiceName:          "HotelTwin",
		SkipUnsupportedMedia: true,
	})
	if err != nil {
		t.Fatal(err)
	}
	if got := len(gw.Procedures()); got < 240 {
		t.Fatalf("expected >= 240 gRPC/Connect procedures, got %d", got)
	}

	srvProtocols := new(http.Protocols)
	srvProtocols.SetHTTP1(true)
	srvProtocols.SetUnencryptedHTTP2(true)
	srv := httptest.NewUnstartedServer(gw.Wrap(h.http))
	srv.Config.Protocols = srvProtocols
	srv.Start()
	t.Cleanup(srv.Close)

	// 1. Create resort levy via Connect binary Protobuf (application/proto)
	createOp := gw.Schema().Operations["/hotel.v1.HotelTwin/CreateResortLevy"]
	createReqMsg := dynamicpb.NewMessage(createOp.RequestDesc)
	createReqMsg.Set(createOp.RequestDesc.Fields().ByName("brand"), protoreflect.ValueOfString("a"))
	createBodyFD := createOp.RequestDesc.Fields().ByName("body")
	createBody := dynamicpb.NewMessage(createBodyFD.Message())
	createBody.Set(createBodyFD.Message().Fields().ByName("name"), protoreflect.ValueOfString("Levy"))
	createBody.Set(createBodyFD.Message().Fields().ByName("rateBps"), protoreflect.ValueOfInt32(250))
	createBody.Set(createBodyFD.Message().Fields().ByName("effectiveOn"), protoreflect.ValueOfString("2026-01-01"))
	createReqMsg.Set(createBodyFD, protoreflect.ValueOfMessage(createBody))
	createRaw, err := proto.Marshal(createReqMsg)
	if err != nil {
		t.Fatal(err)
	}

	cReq, err := http.NewRequestWithContext(t.Context(), http.MethodPost, srv.URL+"/hotel.v1.HotelTwin/CreateResortLevy", bytes.NewReader(createRaw))
	if err != nil {
		t.Fatal(err)
	}
	cReq.Header.Set("Content-Type", "application/proto")
	cReq.Header.Set("Authorization", "Bearer a")
	cReq.Header.Set("X-Trace-Id", "grpc-showcase")
	cRes, err := srv.Client().Do(cReq)
	if err != nil {
		t.Fatal(err)
	}
	cRespBytes, err := io.ReadAll(cRes.Body)
	_ = cRes.Body.Close()
	if err != nil {
		t.Fatal(err)
	}
	if cRes.StatusCode != http.StatusOK {
		t.Fatalf("Connect Proto CreateResortLevy: %d %s", cRes.StatusCode, cRespBytes)
	}
	createRespMsg := dynamicpb.NewMessage(createOp.ResponseDesc)
	if unmarshalErr := proto.Unmarshal(cRespBytes, createRespMsg); unmarshalErr != nil {
		t.Fatal(unmarshalErr)
	}
	createdData := createRespMsg.Get(createOp.ResponseDesc.Fields().ByName("data")).Message()
	levyID := createdData.Get(createdData.Descriptor().Fields().ByName("id")).String()
	if levyID == "" {
		t.Fatal("expected created levy id")
	}

	// 2. Read resort levy via standard gRPC binary Protobuf over unencrypted HTTP/2 (application/grpc)
	showOp := gw.Schema().Operations["/hotel.v1.HotelTwin/ShowResortLevy"]
	showReqMsg := dynamicpb.NewMessage(showOp.RequestDesc)
	showReqMsg.Set(showOp.RequestDesc.Fields().ByName("brand"), protoreflect.ValueOfString("a"))
	showReqMsg.Set(showOp.RequestDesc.Fields().ByName("id"), protoreflect.ValueOfString(levyID))
	showRaw, err := proto.Marshal(showReqMsg)
	if err != nil {
		t.Fatal(err)
	}
	var frameSize uint32
	if n := len(showRaw); n >= 0 && n <= math.MaxUint32 {
		frameSize = uint32(n)
	} else {
		t.Fatalf("gRPC payload out of range: %d", n)
	}
	var grpcFrame bytes.Buffer
	grpcFrame.WriteByte(0)
	if writeErr := binary.Write(&grpcFrame, binary.BigEndian, frameSize); writeErr != nil {
		t.Fatal(writeErr)
	}
	grpcFrame.Write(showRaw)

	clientProtocols := new(http.Protocols)
	clientProtocols.SetUnencryptedHTTP2(true)
	h2Client := &http.Client{Transport: &http.Transport{Protocols: clientProtocols}}
	gReq, err := http.NewRequestWithContext(t.Context(), http.MethodPost, srv.URL+"/hotel.v1.HotelTwin/ShowResortLevy", &grpcFrame)
	if err != nil {
		t.Fatal(err)
	}
	gReq.Header.Set("Content-Type", "application/grpc")
	gReq.Header.Set("TE", "trailers")
	gReq.Header.Set("Authorization", "Bearer a")
	gRes, err := h2Client.Do(gReq)
	if err != nil {
		t.Fatal(err)
	}
	gBody, err := io.ReadAll(gRes.Body)
	_ = gRes.Body.Close()
	if err != nil {
		t.Fatal(err)
	}
	if gRes.StatusCode != http.StatusOK || gRes.Trailer.Get("Grpc-Status") != "0" || len(gBody) < 5 {
		t.Fatalf("gRPC ShowResortLevy: status=%d grpc-status=%q msg=%q", gRes.StatusCode, gRes.Trailer.Get("Grpc-Status"), gRes.Trailer.Get("Grpc-Message"))
	}
	frameLen := binary.BigEndian.Uint32(gBody[1:5])
	showRespMsg := dynamicpb.NewMessage(showOp.ResponseDesc)
	if unmarshalErr := proto.Unmarshal(gBody[5:5+frameLen], showRespMsg); unmarshalErr != nil {
		t.Fatal(unmarshalErr)
	}
	shownData := showRespMsg.Get(showOp.ResponseDesc.Fields().ByName("data")).Message()
	if got := shownData.Get(shownData.Descriptor().Fields().ByName("name")).String(); got != "Levy" {
		t.Fatalf("gRPC ShowResortLevy name = %q, want Levy", got)
	}

	// 3. Step-Up MFA enforcement over Connect JSON: Bearer a -> 403 step_up_required, Bearer a-mfa -> 200 OK
	changePayload := `{"brand":"a","id":"` + levyID + `","If-Match":"\"1\"","body":{"name":"Changed","rateBps":300,"effectiveOn":"2026-06-01"}}`
	deniedReq, err := http.NewRequestWithContext(t.Context(), http.MethodPost, srv.URL+"/hotel.v1.HotelTwin/ChangeResortLevy", strings.NewReader(changePayload))
	if err != nil {
		t.Fatal(err)
	}
	deniedReq.Header.Set("Content-Type", "application/json")
	deniedReq.Header.Set("Authorization", "Bearer a")
	deniedRes, err := srv.Client().Do(deniedReq)
	if err != nil {
		t.Fatal(err)
	}
	deniedBody, err := io.ReadAll(deniedRes.Body)
	_ = deniedRes.Body.Close()
	if err != nil {
		t.Fatal(err)
	}
	if deniedRes.StatusCode != http.StatusForbidden || deniedRes.Header.Get("X-Mtc-Error-Code") != "step_up_required" {
		t.Fatalf("expected step_up_required 403, got %d hdr=%q body=%s", deniedRes.StatusCode, deniedRes.Header.Get("X-Mtc-Error-Code"), deniedBody)
	}

	okReq, err := http.NewRequestWithContext(t.Context(), http.MethodPost, srv.URL+"/hotel.v1.HotelTwin/ChangeResortLevy", strings.NewReader(changePayload))
	if err != nil {
		t.Fatal(err)
	}
	okReq.Header.Set("Content-Type", "application/json")
	okReq.Header.Set("Authorization", "Bearer a-mfa")
	okRes, err := srv.Client().Do(okReq)
	if err != nil {
		t.Fatal(err)
	}
	okBody, err := io.ReadAll(okRes.Body)
	_ = okRes.Body.Close()
	if err != nil {
		t.Fatal(err)
	}
	if okRes.StatusCode != http.StatusOK || !strings.Contains(string(okBody), `"Changed"`) {
		t.Fatalf("expected MFA update 200 Changed, got %d %s", okRes.StatusCode, okBody)
	}
}
