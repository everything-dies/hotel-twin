package integration

import (
	"encoding/json"
	"net/http"
	"strings"
	"sync"
	"testing"

	"github.com/everything-dies/mechanization-takes-command/platform"
)

const planBody = `{"name":"Summer","status":"active","rateCodes":[{"code":"one","currency":"EUR","baseCents":12000},{"code":"two","currency":"EUR","baseCents":14500}]}`

func TestCreatePlan(t *testing.T) {
	for _, tc := range []struct {
		name, externalID string
		status           int
	}{
		{"created", "outside", 201},
		{"missing external ID", "", 422},
		{"child rejected", "outside", 422},
		{"unavailable", "", 503},
	} {
		t.Run(tc.name, func(t *testing.T) {
			var mu sync.Mutex
			var calls []string
			var key, path, hash string
			h := startHotel(t, http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				mu.Lock()
				defer mu.Unlock()
				calls = append(calls, r.Method)
				if key == "" {
					key, path = r.Header.Get("Idempotency-Key"), r.URL.Path
				}
				if key == "" || key != r.Header.Get("Idempotency-Key") || path != r.URL.Path || !strings.HasPrefix(path, "/plans/") {
					t.Errorf("inconsistent plan reference %q, key %q, original %q %q", r.URL.Path, r.Header.Get("Idempotency-Key"), path, key)
				}
				if r.Method == http.MethodDelete {
					w.WriteHeader(http.StatusNoContent)
					return
				}
				var input struct{ Tenant, Status, RateCodeHash string }
				if err := json.NewDecoder(r.Body).Decode(&input); err != nil || input.Tenant != "a" || input.Status != "active" || len(input.RateCodeHash) != 64 {
					t.Errorf("plan sync %+v: %v", input, err)
				}
				hash = input.RateCodeHash
				if tc.status == 503 {
					w.WriteHeader(http.StatusServiceUnavailable)
					return
				}
				platform.WriteJSON(w, 200, map[string]string{"externalId": tc.externalID})
			}))
			if tc.name == "child rejected" {
				// Force the second child to fail after the parent and first rate have been written.
				if _, err := h.admin.Exec(t.Context(), `CREATE TABLE allowed_codes (code text PRIMARY KEY);
        INSERT INTO allowed_codes VALUES ('one');
        ALTER TABLE public.plan_rate_codes ADD FOREIGN KEY (code) REFERENCES allowed_codes(code)`); err != nil {
					t.Fatal(err)
				}
			}
			const pathPlans = "/api/v1/brands/a/plans"
			h.request("a", "POST", pathPlans, planBody, "", 400)
			response := h.request("a", "POST", pathPlans, planBody, "create", tc.status)
			replay := h.request("a", "POST", pathPlans, planBody, "create", tc.status)
			if response.Body.String() != replay.Body.String() {
				t.Fatalf("replayed %s, original %s", replay.Body, response.Body)
			}
			h.request("a", "POST", pathPlans, strings.Replace(planBody, "Summer", "Winter", 1), "create", 422)
			mu.Lock()
			defer mu.Unlock()
			if tc.status == 201 {
				created := decode[struct{ ID string }](t, response)
				if strings.Join(calls, ",") != "PUT" || created.ID == "" {
					t.Fatalf("plan %+v, calls %v", created, calls)
				}
				h.check(`SELECT external_id='outside' AND rate_code_hash=$2 AND status='active' FROM public.plans WHERE tenant='a' AND id=$1`, created.ID, hash)
				h.check(`SELECT count(*)=2 AND sum(base_cents)=26500 FROM public.plan_rate_codes WHERE tenant='a' AND plan_id=$1`, created.ID)
				h.check(`SELECT count(*)=1 FROM public.outbox_messages WHERE topic='audit' AND body->>'action'='plan.created' AND body->>'subject'=$1 AND NOT body::text LIKE '%outside%'`, "plans/"+created.ID)
				return
			}
			want := "PUT,DELETE"
			if tc.status == 503 {
				want = "PUT,PUT"
			}
			if strings.Join(calls, ",") != want {
				t.Fatalf("calls %v, want %s", calls, want)
			}
			h.check(`SELECT NOT EXISTS(SELECT FROM public.plans) AND NOT EXISTS(SELECT FROM public.plan_rate_codes)
        AND NOT EXISTS(SELECT FROM public.outbox_messages)`)
		})
	}
}

func TestChangePlan(t *testing.T) {
	var mu sync.Mutex
	var calls []string
	var lastKey string
	h := startHotel(t, http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		mu.Lock()
		defer mu.Unlock()
		key := r.Header.Get("Idempotency-Key")
		if key == "" || r.URL.Path != "/plans/"+key {
			t.Errorf("missing or inconsistent plan key")
		}
		calls = append(calls, r.Method)
		if r.Method == http.MethodDelete {
			if key != lastKey {
				t.Error("undo key changed")
			}
			w.WriteHeader(http.StatusNoContent)
			return
		}
		lastKey = key
		var request struct{ Tenant, Status string }
		if err := json.NewDecoder(r.Body).Decode(&request); err != nil || request.Tenant != "a" || request.Status == "active" {
			t.Errorf("sync: %+v %v", request, err)
		}
		platform.WriteJSON(w, 200, map[string]string{"externalId": "changed"})
	}))
	checkCalls := func(want string) {
		t.Helper()
		mu.Lock()
		defer mu.Unlock()
		if got := strings.Join(calls, ","); got != want {
			t.Fatalf("calls %q, want %q", got, want)
		}
	}
	h.seed(`INSERT INTO public.plans(tenant,id,name,status,rate_code_hash,external_id,updated_at) VALUES
 ('a','p','Plan','active','old','original',now()),('b','p','Plan','inactive','other','other',now());
 INSERT INTO public.plan_rate_codes(tenant,id,plan_id,code,currency,base_cents,updated_at)
 VALUES ('a','old','p','prior','EUR',50,now())`)
	const path = "/api/v1/brands/a/plans/p"
	h.request("a", "PATCH", path, planBody, "same", 200)
	h.check(`SELECT status='active' AND external_id='original' AND name='Summer' FROM public.plans WHERE tenant='a'`)
	h.check(`SELECT count(*)=2 AND sum(base_cents)=26500 FROM public.plan_rate_codes WHERE tenant='a'`)
	checkCalls("")
	for range 2 {
		h.request("a", "PATCH", path, `{"status":"paused"}`, "change", 200)
	}
	checkCalls("PUT")
	h.check(`SELECT status='paused' AND external_id='changed' FROM public.plans WHERE tenant='a'`)
	h.seed(`ALTER TABLE public.plan_rate_codes ADD CHECK (code <> 'bad')`)
	bad := strings.NewReplacer("active", "cancelled", "two", "bad").Replace(planBody)
	for range 2 {
		h.request("a", "PATCH", path, bad, "undo", 422)
	}
	checkCalls("PUT,PUT,DELETE")
	h.check(`SELECT status='paused' AND version=3 FROM public.plans WHERE tenant='a'`)
	h.check(`SELECT count(*)=2 AND sum(base_cents)=26500 FROM public.plan_rate_codes WHERE tenant='a'`)
	h.check(`SELECT status='inactive' AND version=1 FROM public.plans WHERE tenant='b'`)
}
