package integration

import (
	"encoding/json"
	"errors"
	"net/http"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	"example.com/hotel-twin/store/tables"
	"github.com/everything-dies/mechanization-takes-command/factory"
	"github.com/everything-dies/mechanization-takes-command/platform"
)

func TestMealPackages(t *testing.T) {
	ctx := t.Context()
	var dispatchKey atomic.Value
	var polls atomic.Int32
	server := http.NewServeMux()
	server.HandleFunc("POST /meal-packages", func(w http.ResponseWriter, r *http.Request) {
		var input struct{ Tenant, PlanID string }
		if err := json.NewDecoder(r.Body).Decode(&input); err != nil || input.Tenant != "a" || input.PlanID != "p" {
			t.Errorf("dispatch %+v: %v", input, err)
		}
		if !dispatchKey.CompareAndSwap(nil, r.Header.Get("Idempotency-Key")) {
			t.Error("duplicate dispatch")
		}
		platform.WriteJSON(w, 202, map[string]string{"jobId": "meal-job"})
	})
	server.HandleFunc("GET /meal-packages/meal-job", func(w http.ResponseWriter, _ *http.Request) {
		if polls.Add(1) == 1 {
			platform.WriteJSON(w, 200, map[string]string{"status": "pending"})
			return
		}
		platform.WriteJSON(w, 200, map[string]any{"status": "completed", "resultPayload": map[string]int{"amountCents": 2700}})
	})
	h := startHotel(t, server)
	if _, err := h.admin.Exec(ctx, `INSERT INTO public.plans (tenant,id,name,status,rate_code_hash,updated_at)
        VALUES ('a','p','Plan','active','hash',now())`); err != nil {
		t.Fatal(err)
	}
	const path = "/api/v3/brands/a/plans/p/meal-packages"
	h.request("a", "POST", path, "{}", "", 400)
	h.request("a", "POST", strings.Replace(path, "/p/", "/missing/", 1), "{}", "missing", 404)
	submitted := h.request("a", "POST", path, "{}", "first", 202)
	location := submitted.Header().Get("Location")
	run := decode[platform.Status](t, submitted)
	if run.ID == "" || location != path+"/"+run.ID || run.State != "pending" {
		t.Fatalf("submission %s: %s", location, submitted.Body)
	}
	if h.request("a", "POST", path, "{}", "first", 202).Header().Get("Location") != location {
		t.Fatal("submission created a second run")
	}
	h.request("a", "POST", path, "{}", "second", 409)
	h.request("b", "GET", strings.Replace(location, "/a/", "/b/", 1), "", "", 404)
	change := func(column string) error {
		return h.store.Transaction(ctx, platform.TxOptions{Tenant: "a"}, func(tx platform.Tx) error {
			plan, err := tables.Plans.GetForUpdate(ctx, tx, "p")
			if err != nil {
				return err
			}
			if column == "status" {
				plan.Status = "inactive"
			} else {
				plan.RateCodeHash = "new"
			}
			_, err = tables.Plans.Put(ctx, tx, plan, plan.Version)
			return err
		})
	}
	deadline := time.Now().Add(20 * time.Second)
	for {
		status := decode[platform.Status](t, h.request("reader", "GET", location, "", "", 200))
		if status.State == "ready" {
			if string(status.Result) != `{"resultPayload":{"amountCents":2700}}` || status.FinishedAt != nil {
				t.Fatalf("review %+v", status)
			}
			break
		}
		if (status.State != "pending" && status.State != "running") || time.Now().After(deadline) {
			t.Fatalf("waiting for review: %+v", status)
		}
		time.Sleep(100 * time.Millisecond)
	}
	if dispatchKey.Load() != run.ID+"/dispatch" || polls.Load() != 2 {
		t.Fatalf("dispatch %v, polls %d", dispatchKey.Load(), polls.Load())
	}
	for _, column := range []string{"status", "rate_code_hash"} {
		err := change(column)
		if code, _ := factory.Answer(err); !errors.Is(err, platform.ErrGuarded) || code != 409 {
			t.Fatalf("guard %s: %v (HTTP %d)", column, err, code)
		}
	}
	h.check(`SELECT count(*)=0 FROM public.meal_package_runs WHERE enrolled`)
	h.request("reader", "POST", location+"/enroll", "", "", 403)
	applied := h.request("a", "POST", location+"/enroll", "", "", 200)
	h.request("a", "POST", location+"/enroll", "", "", 200)
	final := h.request("reader", "GET", location, "", "", 200)
	status := decode[platform.Status](t, final)
	if status.ID != run.ID || status.State != "applied" || status.FinishedAt == nil || applied.Body.String() != final.Body.String() {
		t.Fatalf("enrollment %s, final %s", applied.Body, final.Body)
	}
	h.check(`SELECT enrolled AND status='completed' AND result_payload='{"amountCents":2700}'
        FROM public.meal_package_runs WHERE tenant='a' AND plan_id='p' AND id=$1`, run.ID)
	h.check(`SELECT count(*)=3 AND count(DISTINCT body->>'action')=3 AND bool_and(body::text NOT LIKE '%meal-job%')
        FROM public.outbox_messages WHERE topic='audit' AND body->>'action' IN
        ('meal-packages.submitted','meal-packages.ready','meal-packages.applied')`)
	if err := change("status"); err != nil {
		t.Fatalf("guard after enrollment: %v", err)
	}
}
