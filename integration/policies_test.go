package integration

import (
	"context"
	"encoding/json"
	"net/http/httptest"
	"net/url"
	"strings"
	"testing"

	"example.com/hotel-twin/lib/policy"
	"example.com/hotel-twin/service"
	"example.com/hotel-twin/store/migrations"
	"github.com/everything-dies/mechanization-takes-command/platform"
	"github.com/everything-dies/mechanization-takes-command/platform/fake"
	"github.com/everything-dies/mechanization-takes-command/platform/postgres"
	"github.com/everything-dies/mechanization-takes-command/platform/storetest"
	"github.com/open-feature/go-sdk/openfeature"
	"github.com/open-feature/go-sdk/openfeature/isolated"
	"github.com/open-feature/go-sdk/openfeature/memprovider"
)

func TestMain(m *testing.M) { storetest.Run(m, migrations.Files) }

type flagClient struct{ openfeature.IClient }

func (flagClient) Revision(context.Context) (string, error) { return "test", nil }

func decode[T any](t *testing.T, response *httptest.ResponseRecorder) T {
	t.Helper()
	var result T
	if err := json.Unmarshal(response.Body.Bytes(), &result); err != nil {
		t.Fatal(err)
	}
	return result
}

func TestCancellationPolicies(t *testing.T) {
	ctx := t.Context()
	pool := storetest.New(t, `INSERT INTO public.tenants (id,region,name) VALUES
        ('a','eu-central','A'), ('b','eu-central','B')`)
	admin := storetest.Admin(t, pool)
	var major, secured int
	err := pool.QueryRow(ctx, `SELECT current_setting('server_version_num')::int / 10000, count(*)
        FROM pg_class WHERE relnamespace = 'public'::regnamespace
        AND relname IN ('cancellation_policies','plans','plan_rule_links')
        AND relrowsecurity AND relforcerowsecurity`).Scan(&major, &secured)
	if err != nil || major != 17 || secured != 3 {
		t.Fatalf("PostgreSQL %d, forced RLS on %d tenant tables: %v", major, secured, err)
	}

	api := isolated.NewAPI()
	provider := memprovider.NewInMemoryProvider(map[string]memprovider.InMemoryFlag{
		"destination-area-pricing": {State: memprovider.Enabled, DefaultVariant: "on", Variants: map[string]any{"on": true}},
	})
	if err := api.SetProviderAndWait(ctx, provider); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		if err := api.Shutdown(context.WithoutCancel(ctx)); err != nil {
			t.Error(err)
		}
	})
	deployment := platform.Deployment{Region: "eu-central"}
	instance, err := service.NewService(platform.Dependencies{
		Deployment: deployment, Tenants: postgres.NewTenants(pool, deployment),
		Store: postgres.New(pool, postgres.WithMigrations(migrations.Files)),
		Clock: fake.NewClock(), Logger: &fake.Logger{}, Flags: flagClient{api.NewClient()},
		Tokens: fake.Tokens{
			"a":      {UserID: "alice", Tenant: "a", Grants: map[string][]string{"a": {"write"}}},
			"b":      {UserID: "bob", Tenant: "b", Grants: map[string][]string{"b": {"write"}}},
			"reader": {UserID: "reader", Tenant: "a", Grants: map[string][]string{"a": {"read"}}},
		},
	})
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

	request := func(token, method, path, body, match string, want int) *httptest.ResponseRecorder {
		t.Helper()
		req := httptest.NewRequestWithContext(ctx, method, "/api/v1/brands/"+path, strings.NewReader(body))
		req.Header.Set("Authorization", "Bearer "+token)
		req.Header.Set("Content-Type", "application/json")
		if match != "" {
			req.Header.Set("If-Match", match)
		}
		resp := httptest.NewRecorder()
		instance.HTTP.ServeHTTP(resp, req)
		if resp.Code != want {
			t.Fatalf("%s %s: got %d, want %d: %s", method, path, resp.Code, want, resp.Body)
		}
		return resp
	}
	flags := decode[map[string]bool](t, request("a", "GET", "a/destination-areas", "", "", 200))
	if len(flags) != 3 || !flags["destination-area-pricing"] || flags["stay-length-bands-from-table"] || flags["group-booking-blocks-enabled"] {
		t.Fatalf("flags: %v", flags)
	}

	const list = "a/cancellation-policies"
	const other = "b/cancellation-policies"
	const first = `{"name":"Flexible","cutoffHours":24,"penaltyBps":2500}`
	const second = `{"name":"Standard","cutoffHours":48,"penaltyBps":5000}`
	request("reader", "POST", list, first, "", 403)
	request("a", "POST", list, `{"name":"Invalid","penaltyBps":10001}`, "", 400)
	created := decode[policy.Item](t, request("a", "POST", list, first, "", 201))
	if created.ID == "" || created.Name != "Flexible" || created.CutoffHours != 24 || created.PenaltyBps != 2500 {
		t.Fatalf("created: %+v", created)
	}
	path := list + "/" + created.ID
	get := request("reader", "GET", path, "", "", 200)
	tag := get.Header().Get("ETag")
	if tag != `"1"` || decode[policy.Item](t, get) != created {
		t.Fatalf("get: %s %s", tag, get.Body)
	}

	next := decode[policy.Item](t, request("a", "POST", list, second, "", 201))
	type page struct {
		Items []policy.Item
		Next  string
		Total int
	}
	p := decode[page](t, request("a", "GET", list+"?size=1", "", "", 200))
	if p.Total != 2 || len(p.Items) != 1 || p.Items[0] != created || p.Next == "" {
		t.Fatalf("first page: %+v", p)
	}
	p = decode[page](t, request("a", "GET", list+"?size=1&after="+url.QueryEscape(p.Next), "", "", 200))
	if p.Total != 2 || len(p.Items) != 1 || p.Items[0] != next || p.Next != "" {
		t.Fatalf("last page: %+v", p)
	}

	foreign := other + "/" + created.ID
	request("b", "GET", foreign, "", "", 404)
	request("b", "PUT", foreign, second, tag, 404)
	request("b", "DELETE", foreign, "", "", 404)
	if p := decode[page](t, request("b", "GET", other, "", "", 200)); len(p.Items) != 0 || p.Total != 0 {
		t.Fatalf("cross-tenant page: %+v", p)
	}

	request("a", "PUT", path, second, "", 428)
	updated := request("a", "PUT", path, second, tag, 200)
	if updated.Header().Get("ETag") != `"2"` {
		t.Fatalf("updated ETag: %s", updated.Header().Get("ETag"))
	}
	request("a", "PUT", path, first, tag, 412)
	got := decode[policy.Item](t, request("a", "GET", path, "", "", 200))
	if got.ID != created.ID || got.Terms != next.Terms {
		t.Fatalf("stored after stale write: %+v", got)
	}

	if _, err := admin.Exec(ctx, `INSERT INTO public.plans (tenant,id,name,status,rate_code_hash,updated_at)
        VALUES ('a','p','Plan','active','hash',now())`); err != nil {
		t.Fatal(err)
	}
	if _, err := admin.Exec(ctx, `INSERT INTO public.plan_rule_links (tenant,id,plan_id,rule_kind,rule_id)
        VALUES ('a','link','p','cancellation-policy',$1)`, next.ID); err != nil {
		t.Fatal(err)
	}
	request("a", "PUT", list+"/"+next.ID, first, tag, 409)
	request("a", "DELETE", list+"/"+next.ID, "", "", 409)
	request("a", "DELETE", path, "", "", 200)
	request("a", "GET", path, "", "", 404)
	if p := decode[page](t, request("a", "GET", list, "", "", 200)); p.Total != 1 || len(p.Items) != 1 || p.Items[0] != next {
		t.Fatalf("active policies: %+v", p)
	}
	var deleted bool
	if err := admin.QueryRow(ctx, `SELECT NOT active AND version=3 FROM public.cancellation_policies WHERE tenant='a' AND id=$1`, created.ID).Scan(&deleted); err != nil || !deleted {
		t.Fatalf("soft delete: %t, %v", deleted, err)
	}

	var total, creates, changes, deletes, pending int
	err = admin.QueryRow(ctx, `SELECT count(*),
        count(*) FILTER (WHERE body->>'action'='cancellation-policy.created' AND body->>'subject'=$1),
        count(*) FILTER (WHERE body->>'subject'=$1 AND body @> '{
            "actor":"alice","action":"cancellation-policy.changed",
            "before":{"name":"Flexible","version":1},"after":{"name":"Standard","version":2}}'),
        count(*) FILTER (WHERE body->>'action'='cancellation-policy.deleted' AND body->>'subject'=$1),
        count(*) FILTER (WHERE m.tenant='a' AND d.sink='audit' AND d.state='pending')
        FROM public.outbox_messages m
        LEFT JOIN public.outbox_deliveries d ON (d.tenant,d.message_id)=(m.tenant,m.id)
        WHERE m.topic='audit'`, "cancellation_policies/"+created.ID).Scan(&total, &creates, &changes, &deletes, &pending)
	if err != nil || total != 4 || creates != 1 || changes != 1 || deletes != 1 || pending != 4 {
		t.Fatalf("audits: total %d, created %d, changed %d, deleted %d, pending %d: %v", total, creates, changes, deletes, pending, err)
	}
}
