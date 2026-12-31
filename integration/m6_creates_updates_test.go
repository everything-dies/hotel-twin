package integration

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/everything-dies/mechanization-takes-command/platform"
	"github.com/everything-dies/mechanization-takes-command/platform/fake"
)

func TestM6_CreatesAndOptimisticUpdates(t *testing.T) {
	ctx := t.Context()
	h := startHotel(t, nil, func(deps *platform.Dependencies) {
		deps.Tokens.(fake.Tokens)["a-mfa"] = platform.Identity{UserID: "alice", Tenant: "a", Grants: map[string][]string{"a": {"write"}}, AuthMethods: []string{"pwd", "otp"}, AuthTime: deps.Clock.Now()}
	})

	reqMatch := func(token, method, path, body, ifMatch string, want int) *httptest.ResponseRecorder {
		t.Helper()
		req := httptest.NewRequestWithContext(ctx, method, path, strings.NewReader(body))
		req.Header.Set("Authorization", "Bearer "+token)
		req.Header.Set("Content-Type", "application/json")
		if ifMatch != "" {
			req.Header.Set("If-Match", ifMatch)
		}
		return h.send(req, want)
	}

	// ------------------------------------------------------------------------
	// 1. Late Check-Out Rules (Rows 112 / 113)
	// ------------------------------------------------------------------------
	t.Run("LateCheckOutRules", func(t *testing.T) {
		const listPath = "/api/v1/brands/a/late-check-out-rules"
		createBody := `{"name":"Late Checkout Rule A","active":true,"tiers":[{"checkoutHour":14,"feeCents":2500},{"checkoutHour":16,"feeCents":5000}]}`

		// Create rule (F09)
		resp := reqMatch("a", http.MethodPost, listPath, createBody, "", http.StatusCreated)
		created := decode[struct {
			ID     string `json:"id"`
			Name   string `json:"name"`
			Active bool   `json:"active"`
			Tiers  []struct {
				CheckoutHour int32 `json:"checkoutHour"`
				FeeCents     int64 `json:"feeCents"`
			} `json:"tiers"`
		}](t, resp)
		if created.ID == "" || created.Name != "Late Checkout Rule A" || len(created.Tiers) != 2 {
			t.Fatalf("created late checkout rule: %+v", created)
		}

		itemPath := listPath + "/" + created.ID

		// GET returns ETag "1"
		getResp := reqMatch("a", http.MethodGet, itemPath, "", "", http.StatusOK)
		etag := getResp.Header().Get("ETag")
		if etag != `"1"` {
			t.Fatalf("expected initial ETag \"1\", got %q", etag)
		}

		// Cross-tenant read -> 404
		foreignPath := "/api/v1/brands/b/late-check-out-rules/" + created.ID
		reqMatch("b", http.MethodGet, foreignPath, "", "", http.StatusNotFound)

		// PUT without If-Match -> 428 Precondition Required (F10)
		updateBody := `{"name":"Late Checkout Rule Updated","active":true,"tiers":[{"checkoutHour":15,"feeCents":3500}]}`
		reqMatch("a", http.MethodPut, itemPath, updateBody, "", http.StatusPreconditionRequired)

		// PUT with stale If-Match -> 412 Precondition Failed
		reqMatch("a", http.MethodPut, itemPath, updateBody, `"99"`, http.StatusPreconditionFailed)

		// PUT with valid If-Match -> 200 OK
		updateResp := reqMatch("a", http.MethodPut, itemPath, updateBody, etag, http.StatusOK)
		newEtag := updateResp.Header().Get("ETag")
		if newEtag != `"2"` {
			t.Fatalf("expected updated ETag \"2\", got %q", newEtag)
		}
		updated := decode[struct {
			ID    string `json:"id"`
			Name  string `json:"name"`
			Tiers []struct {
				CheckoutHour int32 `json:"checkoutHour"`
				FeeCents     int64 `json:"feeCents"`
			} `json:"tiers"`
		}](t, updateResp)
		if updated.Name != "Late Checkout Rule Updated" || len(updated.Tiers) != 1 || updated.Tiers[0].CheckoutHour != 15 {
			t.Fatalf("updated rule mismatch: %+v", updated)
		}

		// Verify audit records
		var createdAudits, changedAudits int
		err := h.admin.QueryRow(ctx, `SELECT
			count(*) FILTER (WHERE body->>'action' = 'late-check-out-rule.created' AND body->>'subject' = $1),
			count(*) FILTER (WHERE body->>'action' = 'late-check-out-rule.changed' AND body->>'subject' = $1)
			FROM public.outbox_messages WHERE topic = 'audit'`, "late_check_out_rules/"+created.ID).Scan(&createdAudits, &changedAudits)
		if err != nil || createdAudits != 1 || changedAudits != 1 {
			t.Fatalf("audit verification failed: created=%d, changed=%d, err=%v", createdAudits, changedAudits, err)
		}
	})

	// ------------------------------------------------------------------------
	// 2. Loyalty Exclusions (Rows 97 / 101)
	// ------------------------------------------------------------------------
	t.Run("LoyaltyExclusions", func(t *testing.T) {
		const listPath = "/api/v1/brands/a/loyalty-exclusions"
		createBody := `{"name":"Loyalty VIP","payload":{"gold":false,"platinum":true}}`

		// Create exclusion (F09) -> initial revision 1
		resp := reqMatch("a", http.MethodPost, listPath, createBody, "", http.StatusCreated)
		created := decode[struct {
			ID        string          `json:"id"`
			Name      string          `json:"name"`
			VersionID string          `json:"versionId"`
			Revision  int32           `json:"revision"`
			Payload   json.RawMessage `json:"payload"`
		}](t, resp)
		if created.ID == "" || created.Revision != 1 || created.VersionID == "" {
			t.Fatalf("created loyalty exclusion: %+v", created)
		}

		itemPath := listPath + "/" + created.ID

		// GET check ETag (created at version 1, updated to version 2 when setting current_version_id)
		getResp := reqMatch("a", http.MethodGet, itemPath, "", "", http.StatusOK)
		etag := getResp.Header().Get("ETag")
		if etag != `"2"` {
			t.Fatalf("expected initial ETag \"2\", got %q", etag)
		}

		// PUT without If-Match -> 428
		updateBody := `{"name":"Loyalty VIP Revised","payload":{"gold":true,"platinum":true}}`
		reqMatch("a", http.MethodPut, itemPath, updateBody, "", http.StatusPreconditionRequired)

		// PUT with correct If-Match -> 200, advances revision to 2 (F10) and ETag to 3
		updateResp := reqMatch("a", http.MethodPut, itemPath, updateBody, etag, http.StatusOK)
		if newEtag := updateResp.Header().Get("ETag"); newEtag != `"3"` {
			t.Fatalf("expected updated ETag \"3\", got %q", newEtag)
		}
		updated := decode[struct {
			ID        string          `json:"id"`
			Name      string          `json:"name"`
			VersionID string          `json:"versionId"`
			Revision  int32           `json:"revision"`
			Payload   json.RawMessage `json:"payload"`
		}](t, updateResp)
		if updated.Revision != 2 || updated.VersionID == created.VersionID {
			t.Fatalf("updated loyalty exclusion should have revision 2 and new versionId: %+v", updated)
		}

		// Verify that DB has exactly 2 versions
		var versionCount int
		err := h.admin.QueryRow(ctx, `SELECT count(*) FROM public.loyalty_exclusion_versions WHERE tenant = 'a' AND exclusion_id = $1`, created.ID).Scan(&versionCount)
		if err != nil || versionCount != 2 {
			t.Fatalf("expected 2 versions in database, got %d (err: %v)", versionCount, err)
		}

		// Verify audit
		var createdAudits, changedAudits int
		err = h.admin.QueryRow(ctx, `SELECT
			count(*) FILTER (WHERE body->>'action' = 'loyalty-exclusion.created' AND body->>'subject' = $1),
			count(*) FILTER (WHERE body->>'action' = 'loyalty-exclusion.changed' AND body->>'subject' = $1)
			FROM public.outbox_messages WHERE topic = 'audit'`, "loyalty_exclusions/"+created.ID).Scan(&createdAudits, &changedAudits)
		if err != nil || createdAudits != 1 || changedAudits != 1 {
			t.Fatalf("audit verification failed for loyalty exclusion: created=%d, changed=%d, err=%v", createdAudits, changedAudits, err)
		}
	})

	// ------------------------------------------------------------------------
	// 3. Control Rules Singleton (Row 94)
	// ------------------------------------------------------------------------
	t.Run("ControlRulesSingleton", func(t *testing.T) {
		const path = "/api/v1/brands/a/control-rules"
		firstBody := `{"payload":{"auto_rehearsal":true,"max_revisions":5}}`

		// PATCH singleton (F09)
		resp := reqMatch("a", http.MethodPatch, path, firstBody, "", http.StatusOK)
		res1 := decode[struct {
			ID      string          `json:"id"`
			Payload json.RawMessage `json:"payload"`
		}](t, resp)
		if res1.ID != "default" {
			t.Fatalf("expected ID 'default', got %q", res1.ID)
		}

		// GET to verify stored payload
		getResp := reqMatch("a", http.MethodGet, path, "", "", http.StatusOK)
		getRes := decode[struct {
			ID      string          `json:"id"`
			Payload json.RawMessage `json:"payload"`
		}](t, getResp)
		if getRes.ID != "default" || !strings.Contains(string(getRes.Payload), "max_revisions") {
			t.Fatalf("stored control rules: %+v", getRes)
		}

		// Update via PATCH
		secondBody := `{"payload":{"auto_rehearsal":false,"max_revisions":10}}`
		reqMatch("a", http.MethodPatch, path, secondBody, "", http.StatusOK)

		// Verify audit
		var changedAudits int
		err := h.admin.QueryRow(ctx, `SELECT
			count(*) FILTER (WHERE body->>'action' = 'control-rules.changed' AND body->>'subject' = 'control_rules/default')
			FROM public.outbox_messages WHERE topic = 'audit'`).Scan(&changedAudits)
		if err != nil || changedAudits != 2 {
			t.Fatalf("expected 2 control-rules audit records, got %d (err: %v)", changedAudits, err)
		}
	})

	// ------------------------------------------------------------------------
	// 4. Resort Levies (Rows 171 / 172)
	// ------------------------------------------------------------------------
	t.Run("ResortLevies", func(t *testing.T) {
		const listPath = "/api/v1/brands/a/resort-levies"
		createBody := `{"name":"Environmental Levy","rateBps":250,"effectiveOn":"2026-01-01"}`

		// Create levy (F09)
		resp := reqMatch("a", http.MethodPost, listPath, createBody, "", http.StatusCreated)
		created := decode[struct {
			ID        string `json:"id"`
			Name      string `json:"name"`
			RateBps   int32  `json:"rateBps"`
			Revisions []struct {
				Revision    int32  `json:"revision"`
				RateBps     int32  `json:"rateBps"`
				EffectiveOn string `json:"effectiveOn"`
			} `json:"revisions"`
		}](t, resp)
		if created.ID == "" || len(created.Revisions) != 1 || created.Revisions[0].Revision != 1 {
			t.Fatalf("created resort levy: %+v", created)
		}

		itemPath := listPath + "/" + created.ID

		// GET ETag
		getResp := reqMatch("a", http.MethodGet, itemPath, "", "", http.StatusOK)
		etag := getResp.Header().Get("ETag")
		if etag != `"1"` {
			t.Fatalf("expected ETag \"1\", got %q", etag)
		}

		// Update levy (F10) -> appends revision 2
		updateBody := `{"name":"Environmental Levy Updated","rateBps":300,"effectiveOn":"2026-06-01"}`
		updateResp := reqMatch("a-mfa", http.MethodPut, itemPath, updateBody, etag, http.StatusOK)
		updated := decode[struct {
			ID        string `json:"id"`
			RateBps   int32  `json:"rateBps"`
			Revisions []struct {
				Revision int32 `json:"revision"`
				RateBps  int32 `json:"rateBps"`
			} `json:"revisions"`
		}](t, updateResp)
		if updated.RateBps != 300 || len(updated.Revisions) != 2 {
			t.Fatalf("updated levy should have rateBps 300 and 2 revisions: %+v", updated)
		}
	})

	// ------------------------------------------------------------------------
	// 5. One-time Repeat Refusal 409 (Rows 200, 201, 225)
	// ------------------------------------------------------------------------
	t.Run("OneTimeRepeatRefusals", func(t *testing.T) {
		// Row 200: Yield Projections
		const yieldPath = "/api/v1/brands/a/yield-tools/yield-projection"
		yieldBody := `{"name":"Initial Yield Projection"}`
		reqMatch("a", http.MethodPost, yieldPath, yieldBody, "", http.StatusCreated)
		// Repeat must be refused with 409 Conflict
		reqMatch("a", http.MethodPost, yieldPath, yieldBody, "", http.StatusConflict)

		// Verify 4 linked rows exist in DB
		var projCount, winCount, tierCount, targetCount int
		err := h.admin.QueryRow(ctx, `SELECT
			(SELECT count(*) FROM public.yield_projections WHERE tenant = 'a' AND id = 'initial'),
			(SELECT count(*) FROM public.yield_projection_windows WHERE tenant = 'a' AND projection_id = 'initial'),
			(SELECT count(*) FROM public.yield_projection_tiers WHERE tenant = 'a'),
			(SELECT count(*) FROM public.yield_projection_targets WHERE tenant = 'a')`).Scan(&projCount, &winCount, &tierCount, &targetCount)
		if err != nil || projCount != 1 || winCount != 1 || tierCount != 1 || targetCount != 1 {
			t.Fatalf("expected 4 linked rows for yield projection: proj=%d, win=%d, tier=%d, target=%d, err=%v", projCount, winCount, tierCount, targetCount, err)
		}

		// Row 201: Seven Day Estimates
		const sevenDayPath = "/api/v1/brands/a/yield-tools/seven-day-estimate"
		sevenDayBody := `{"horizonCents":500000}`
		reqMatch("a", http.MethodPost, sevenDayPath, sevenDayBody, "", http.StatusCreated)
		// Repeat must be refused with 409 Conflict
		reqMatch("a", http.MethodPost, sevenDayPath, sevenDayBody, "", http.StatusConflict)

		// Row 225: Undo Test Arm Bindings
		// Seed trial records and test_arm_bindings for source trial
		h.seed(`INSERT INTO public.trials (tenant, id, name, status, updated_at) VALUES
			('a', 'trial-src', 'Source Trial', 'active', now()),
			('a', 'trial-dst', 'Target Trial', 'active', now())`)
		h.seed(`INSERT INTO public.test_arm_bindings (tenant, id, trial_id, arm_code, room_code, updated_at) VALUES
			('a', 'bind-1', 'trial-src', 'arm-1', 'std', now()),
			('a', 'bind-2', 'trial-src', 'arm-2', 'dlx', now())`)

		const undoPath = "/api/v1/brands/a/undo-test-arm-bindings"
		undoBody := `{"sourceTrialId":"trial-src","targetTrialId":"trial-dst"}`
		resp := reqMatch("a", http.MethodPost, undoPath, undoBody, "", http.StatusCreated)
		undoRes := decode[struct {
			Copied        int    `json:"copied"`
			SourceTrialID string `json:"sourceTrialId"`
			TargetTrialID string `json:"targetTrialId"`
		}](t, resp)
		if undoRes.Copied != 2 {
			t.Fatalf("expected 2 copied bindings, got %d", undoRes.Copied)
		}

		// Repeat must be refused with 409 Conflict
		reqMatch("a", http.MethodPost, undoPath, undoBody, "", http.StatusConflict)

		// Check copied bindings in DB
		var dstBindings int
		err = h.admin.QueryRow(ctx, `SELECT count(*) FROM public.test_arm_bindings WHERE tenant = 'a' AND trial_id = 'trial-dst'`).Scan(&dstBindings)
		if err != nil || dstBindings != 2 {
			t.Fatalf("expected 2 bindings on trial-dst, got %d (err: %v)", dstBindings, err)
		}
	})
}
