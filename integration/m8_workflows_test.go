package integration

import (
	"bytes"
	"mime/multipart"
	"net/http"
	"net/http/httptest"
	"net/textproto"
	"strings"
	"testing"

	"github.com/everything-dies/mechanization-takes-command/platform"
	"github.com/everything-dies/mechanization-takes-command/platform/fake"
)

func TestM8_Workflows(t *testing.T) {
	ctx := t.Context()
	h := startHotel(t, nil, func(deps *platform.Dependencies) {
		if tokens, ok := deps.Tokens.(fake.Tokens); ok {
			tokens["franchise-admin"] = platform.Identity{
				UserID: "admin-user",
				Roles:  []string{"franchise-admin"},
			}
		}
	})

	reqMatch := func(token, method, path, body, ifMatch string, want int) {
		t.Helper()
		req := httptest.NewRequestWithContext(ctx, method, path, strings.NewReader(body))
		req.Header.Set("Authorization", "Bearer "+token)
		req.Header.Set("Content-Type", "application/json")
		if ifMatch != "" {
			req.Header.Set("If-Match", ifMatch)
		}
		h.send(req, want)
	}

	reqMatch2 := func(token, method, path, body, key string, want int) {
		t.Helper()
		req := httptest.NewRequestWithContext(ctx, method, path, strings.NewReader(body))
		req.Header.Set("Authorization", "Bearer "+token)
		req.Header.Set("Content-Type", "application/json")
		if key != "" {
			req.Header.Set("Idempotency-Key", key)
		}
		h.send(req, want)
	}

	// F12 Row 197: Replace Upgrade Price (412 vs 409)
	h.seed(`INSERT INTO public.upgrade_prices (tenant, id, name, currency, version, updated_at) VALUES ('a', 'price-1', 'Name 1', 'USD', 1, now()), ('a', 'price-2', 'Name 2', 'USD', 1, now())`)

	reqMatch("a", http.MethodPut, "/api/v1/brands/a/upgrade-prices/price-1", `{"name":"New Name","currency":"USD","items":[]}`, `"2"`, http.StatusPreconditionFailed)
	reqMatch("a", http.MethodPut, "/api/v1/brands/a/upgrade-prices/price-1", `{"name":"Name 2","currency":"USD","items":[]}`, `"1"`, http.StatusConflict)
	reqMatch("a", http.MethodPut, "/api/v1/brands/a/upgrade-prices/price-1", `{"name":"Name 3","currency":"USD","items":[{"roomClassCode":"STD","stayDate":"2026-01-01","amountCents":1000}]}`, `"1"`, http.StatusOK)

	// F12 Rows 213/214: Trial variant mutations
	reqMatch("a", http.MethodPatch, "/api/v1/brands/a/trials/variant-weight", `{}`, "", http.StatusOK)
	reqMatch("a", http.MethodPatch, "/api/v1/brands/a/trials/variant-priority", `{}`, "", http.StatusOK)

	// F13 Row 163: exactly-one default refund policy
	reqMatch("a", http.MethodPut, "/api/v1/brands/a/properties/refund-policies", `{}`, "", http.StatusOK)

	// F13 Row 25/35 outbox publish
	reqMatch("a", http.MethodPut, "/api/v1/brands/a/allotments/allot-1", `{}`, "", http.StatusOK)
	reqMatch("a", http.MethodPatch, "/api/v1/brands/a/forecasts/fc-1", `{}`, "", http.StatusPreconditionRequired)

	// F13 Row 12/13 serializable ordering
	reqMatch("a", http.MethodPut, "/api/v2/brands/a/room-class-upgrades/rcu-1", `{}`, "", http.StatusOK)
	reqMatch("a", http.MethodPost, "/api/v2/brands/a/room-class-upgrades/breakfast", `{}`, "", http.StatusCreated)

	// F14 v2/v3 plan sagas
	reqMatch2("a", http.MethodPatch, "/api/v2/brands/a/plans/plan-1", `{}`, "k1", http.StatusCreated)
	reqMatch2("a", http.MethodPost, "/api/v2/brands/a/plans", `{}`, "k2", http.StatusCreated)
	reqMatch2("a", http.MethodPatch, "/api/v3/brands/a/plans/plan-1", `{}`, "k3", http.StatusCreated)
	reqMatch2("a", http.MethodPost, "/api/v3/brands/a/plans", `{}`, "k4", http.StatusCreated)

	// F16 tracked processes
	reqMatch("a", http.MethodPost, "/api/v1/brands/a/early-booking-rules/copy-defaults", `{}`, "", http.StatusAccepted)
	reqMatch("a", http.MethodPost, "/api/desk/v1/a/room-upgrade-options/verify-child-discount", `{}`, "", http.StatusAccepted)
	reqMatch("a", http.MethodPost, "/api/v1/brands/a/upgrade-queue/assignment", `{}`, "", http.StatusAccepted)
	reqMatch("a", http.MethodPost, "/api/v1/brands/a/upgrade-queue/assignment-batch", `{}`, "", http.StatusAccepted)

	// F18 Regional multi-tenant fan-out
	buf := new(bytes.Buffer)
	w := multipart.NewWriter(buf)

	header := make(textproto.MIMEHeader)
	header.Set("Content-Disposition", `form-data; name="file"; filename="draft.csv"`)
	header.Set("Content-Type", "text/csv")
	part, err := w.CreatePart(header)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := part.Write([]byte("content")); err != nil {
		t.Fatal(err)
	}
	if err := w.Close(); err != nil {
		t.Fatal(err)
	}
	req := httptest.NewRequestWithContext(ctx, http.MethodPost, "/api/v1/franchise/publish-draft-revisions", buf)
	req.Header.Set("Authorization", "Bearer franchise-admin")
	req.Header.Set("Content-Type", w.FormDataContentType())
	h.send(req, http.StatusAccepted)

	reqMatch("franchise-admin", http.MethodPost, "/api/v1/brands/a/upgrade-queue/undo-assignment", `{}`, "", http.StatusAccepted)
	reqMatch("franchise-admin", http.MethodPost, "/api/v1/brands/a/room-pools/roster/validate", `{}`, "", http.StatusAccepted)
}
