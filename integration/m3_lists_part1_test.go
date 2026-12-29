package integration

import (
	"encoding/json"
	"net/http"
	"testing"

	"example.com/hotel-twin/lib/plan"
)

func TestM3_PlansV2_List_Row67(t *testing.T) {
	h := startHotel(t, nil)

	h.seed(`INSERT INTO public.plans (tenant, id, name, status, rate_code_hash, updated_at)
		VALUES ('a', 'p-v2-1', 'Alpha Plan', 'active', 'hash-1', now()),
		       ('a', 'p-v2-2', 'Beta Plan', 'draft', 'hash-2', now()),
		       ('b', 'p-v2-b', 'Tenant B Plan', 'active', 'hash-b', now())`)
	h.seed(`INSERT INTO public.plan_rate_codes (tenant, id, plan_id, code, currency, base_cents, updated_at)
		VALUES ('a', 'prc-v2-1', 'p-v2-1', 'STD', 'EUR', 12000, now()),
		       ('a', 'prc-v2-2', 'p-v2-1', 'DLX', 'EUR', 18000, now()),
		       ('a', 'prc-v2-3', 'p-v2-2', 'ECO', 'EUR', 8000, now()),
		       ('b', 'prc-v2-b', 'p-v2-b', 'STD-B', 'USD', 15000, now())`)

	// 1. Tenant 'a' lists plans with rate codes
	respA := h.request("a", http.MethodGet, "/api/v2/brands/a/plans", "", "", http.StatusOK)
	listA := decode[struct {
		Plans []struct {
			ID        string          `json:"id"`
			Name      string          `json:"name"`
			Status    string          `json:"status"`
			RateCodes []plan.RateCode `json:"rateCodes"`
		} `json:"plans"`
	}](t, respA)

	if len(listA.Plans) != 2 {
		t.Fatalf("expected 2 plans for tenant a, got %d: %+v", len(listA.Plans), listA.Plans)
	}
	if listA.Plans[0].ID != "p-v2-1" || len(listA.Plans[0].RateCodes) != 2 {
		t.Fatalf("unexpected plan 0: %+v", listA.Plans[0])
	}
	if listA.Plans[1].ID != "p-v2-2" || len(listA.Plans[1].RateCodes) != 1 {
		t.Fatalf("unexpected plan 1: %+v", listA.Plans[1])
	}

	// 2. Tenant 'b' isolation: only sees tenant 'b' plans
	respB := h.request("b", http.MethodGet, "/api/v2/brands/b/plans", "", "", http.StatusOK)
	listB := decode[struct {
		Plans []struct {
			ID string `json:"id"`
		} `json:"plans"`
	}](t, respB)

	if len(listB.Plans) != 1 || listB.Plans[0].ID != "p-v2-b" {
		t.Fatalf("unexpected plans for tenant b: %+v", listB.Plans)
	}
}

func TestM3_PostReadOnlyPreviews_Rows65And91(t *testing.T) {
	h := startHotel(t, nil)

	// Seed draft revision for Row 65
	h.seed(`INSERT INTO public.draft_revisions (tenant, id, position, revision_code, payload, updated_at)
		VALUES ('a', 'rev-1', 1, 'rev-code-1', '{"upgrades":[{"id":"upg-1","name":"Deluxe"}]}'::jsonb, now())`)

	// Seed plan data for Row 91
	h.seed(`INSERT INTO public.plans (tenant, id, name, status, rate_code_hash, updated_at)
		VALUES ('a', 'p-tmpl-1', 'Template Plan', 'active', 'hash-tmpl', now())`)
	h.seed(`INSERT INTO public.plan_rate_codes (tenant, id, plan_id, code, currency, base_cents, updated_at)
		VALUES ('a', 'prc-tmpl-1', 'p-tmpl-1', 'STD', 'EUR', 10000, now())`)
	h.seed(`INSERT INTO public.plan_rule_links (tenant, id, plan_id, rule_kind, rule_id)
		VALUES ('a', 'prl-1', 'p-tmpl-1', 'cancellation-policy', 'cp-1')`)

	// 1. Row 65: POST readonly preview of draft upgrades
	resp65 := h.request("a", http.MethodPost, "/api/v1/brands/a/plans/publish/draft-upgrades", `{}`, "", http.StatusOK)
	draft := decode[struct {
		Draft    json.RawMessage `json:"draft"`
		Revision string          `json:"revision"`
	}](t, resp65)

	if draft.Revision != "rev-code-1" || len(draft.Draft) == 0 {
		t.Fatalf("unexpected draft: %+v", draft)
	}

	// 2. Row 91: POST readonly template preview
	resp91 := h.request("a", http.MethodPost, "/api/v3/brands/a/plans/p-tmpl-1/save/template", `{}`, "", http.StatusOK)
	tmpl := decode[struct {
		Preview struct {
			PlanID         string          `json:"planId"`
			Name           string          `json:"name"`
			Status         string          `json:"status"`
			RateCodes      []plan.RateCode `json:"rateCodes"`
			RuleLinksCount int             `json:"ruleLinksCount"`
		} `json:"preview"`
	}](t, resp91)

	if tmpl.Preview.PlanID != "p-tmpl-1" || tmpl.Preview.Name != "Template Plan" || tmpl.Preview.RuleLinksCount != 1 {
		t.Fatalf("unexpected template preview: %+v", tmpl.Preview)
	}

	// 3. Row 91: Missing plan 404
	h.request("a", http.MethodPost, "/api/v3/brands/a/plans/nonexistent/save/template", `{}`, "", http.StatusNotFound)

	// 4. Row 91: Cross-tenant isolation 404
	h.request("b", http.MethodPost, "/api/v3/brands/b/plans/p-tmpl-1/save/template", `{}`, "", http.StatusNotFound)
}

func TestM3_FlowRunAndGuardStatus_Rows81_82_87_88(t *testing.T) {
	h := startHotel(t, nil)

	h.seed(`INSERT INTO public.plans (tenant, id, name, status, rate_code_hash, updated_at)
		VALUES ('a', 'p-flow-1', 'Flow Test Plan', 'active', 'hash-flow', now())`)
	h.seed(`INSERT INTO public.meal_package_runs (tenant, id, plan_id, status, enrolled, result_payload, updated_at)
		VALUES ('a', 'mpr-f-1', 'p-flow-1', 'completed', true, '{"package":"full-board"}'::jsonb, now()),
		       ('a', 'mpr-f-2', 'p-flow-1', 'pending', false, NULL, now())`)
	h.seed(`INSERT INTO public.group_booking_blocks (tenant, id, plan_id, status, result_bucket, result_object, updated_at)
		VALUES ('a', 'gbb-1', 'p-flow-1', 'completed', 'results', 'block-1.json', now())`)

	// 1. Row 81: GET meal packages for plan
	resp81 := h.request("a", http.MethodGet, "/api/v3/brands/a/plans/p-flow-1/meal-packages", "", "", http.StatusOK)
	mpr := decode[struct {
		Runs []struct {
			ID       string `json:"id"`
			PlanID   string `json:"planId"`
			Status   string `json:"status"`
			Enrolled bool   `json:"enrolled"`
			Guarded  bool   `json:"guarded"`
		} `json:"runs"`
	}](t, resp81)

	if len(mpr.Runs) != 2 || mpr.Runs[0].ID != "mpr-f-1" || !mpr.Runs[0].Enrolled {
		t.Fatalf("unexpected meal package runs: %+v", mpr.Runs)
	}

	// Row 81: 404 on missing plan
	h.request("a", http.MethodGet, "/api/v3/brands/a/plans/nonexistent/meal-packages", "", "", http.StatusNotFound)

	// 2. Row 82: GET meal packages summary (guard status check)
	resp82 := h.request("a", http.MethodGet, "/api/v3/brands/a/plans/p-flow-1/meal-packages/summary", "", "", http.StatusOK)
	summary := decode[struct {
		PlanID  string `json:"planId"`
		Guarded bool   `json:"guarded"`
	}](t, resp82)

	if summary.PlanID != "p-flow-1" {
		t.Fatalf("unexpected meal package summary: %+v", summary)
	}

	// Row 82: 404 on missing plan and cross-tenant
	h.request("a", http.MethodGet, "/api/v3/brands/a/plans/nonexistent/meal-packages/summary", "", "", http.StatusNotFound)
	h.request("b", http.MethodGet, "/api/v3/brands/b/plans/p-flow-1/meal-packages/summary", "", "", http.StatusNotFound)

	// 3. Row 87: GET group bookings plans
	resp87 := h.request("a", http.MethodGet, "/api/v3/brands/a/group-bookings/plans", "", "", http.StatusOK)
	gbPlans := decode[struct {
		Plans []struct {
			PlanID      string `json:"planId"`
			BlocksCount int    `json:"blocksCount"`
		} `json:"plans"`
	}](t, resp87)

	if len(gbPlans.Plans) != 1 || gbPlans.Plans[0].PlanID != "p-flow-1" || gbPlans.Plans[0].BlocksCount != 1 {
		t.Fatalf("unexpected group bookings plans: %+v", gbPlans.Plans)
	}

	// 4. Row 88: GET plan group bookings blocks
	resp88 := h.request("a", http.MethodGet, "/api/v3/brands/a/plans/p-flow-1/group-bookings/blocks", "", "", http.StatusOK)
	blocks := decode[struct {
		Blocks []struct {
			ID     string `json:"id"`
			PlanID string `json:"planId"`
			Status string `json:"status"`
		} `json:"blocks"`
	}](t, resp88)

	if len(blocks.Blocks) != 1 || blocks.Blocks[0].ID != "gbb-1" {
		t.Fatalf("unexpected blocks: %+v", blocks.Blocks)
	}

	// Row 88: 404 on missing plan and cross-tenant
	h.request("a", http.MethodGet, "/api/v3/brands/a/plans/nonexistent/group-bookings/blocks", "", "", http.StatusNotFound)
	h.request("b", http.MethodGet, "/api/v3/brands/b/plans/p-flow-1/group-bookings/blocks", "", "", http.StatusNotFound)
}

func TestM3_ExclusionsAndConflicts_Rows99_105_2_4_73_74(t *testing.T) {
	h := startHotel(t, nil)

	// Seed exclusions
	h.seed(`INSERT INTO public.loyalty_exclusions (tenant, id, name, updated_at)
		VALUES ('a', 'le-test-1', 'VIP Exclusion', now())`)
	h.seed(`INSERT INTO public.room_class_exclusions (tenant, id, name, updated_at)
		VALUES ('a', 'rce-test-1', 'Suite Exclusion', now())`)

	// Seed plan and rate codes
	h.seed(`INSERT INTO public.plans (tenant, id, name, status, rate_code_hash, updated_at)
		VALUES ('a', 'p-excl-1', 'Exclusion Plan', 'active', 'hash-e', now())`)
	h.seed(`INSERT INTO public.plan_rate_codes (tenant, id, plan_id, code, currency, base_cents, updated_at)
		VALUES ('a', 'prc-e-1', 'p-excl-1', 'STD', 'EUR', 10000, now())`)

	// Seed upgrade and rank
	h.seed(`INSERT INTO public.room_class_upgrades (tenant, id, name, position, active, payload, updated_at)
		VALUES ('a', 'upg-e-1', 'Upgrade One', 1, true, '{}'::jsonb, now())`)
	h.seed(`INSERT INTO public.room_class_upgrade_ranks (tenant, id, upgrade_id, rank_order, room_class_code, updated_at)
		VALUES ('a', 'rank-e-1', 'upg-e-1', 1, 'STE', now())`)

	// Seed links causing conflicts (rate_code_id references plan_rate_codes.id)
	h.seed(`INSERT INTO public.plan_loyalty_exclusions (tenant, id, plan_id, rate_code_id, exclusion_id)
		VALUES ('a', 'ple-1', 'p-excl-1', 'prc-e-1', 'le-test-1')`)
	h.seed(`INSERT INTO public.room_class_upgrade_loyalty_exclusions (tenant, id, upgrade_id, rank_id, exclusion_id, updated_at)
		VALUES ('a', 'ule-1', 'upg-e-1', 'rank-e-1', 'le-test-1', now())`)
	h.seed(`INSERT INTO public.plan_room_class_exclusions (tenant, id, plan_id, rate_code_id, exclusion_id)
		VALUES ('a', 'prce-1', 'p-excl-1', 'prc-e-1', 'rce-test-1')`)
	h.seed(`INSERT INTO public.room_class_upgrade_room_exclusions (tenant, id, upgrade_id, exclusion_id, updated_at)
		VALUES ('a', 'ure-1', 'upg-e-1', 'rce-test-1', now())`)

	// 1. Row 99: Loyalty exclusion conflicts
	resp99 := h.request("a", http.MethodGet, "/api/v1/brands/a/loyalty-exclusions/le-test-1/conflicts", "", "", http.StatusOK)
	conflicts99 := decode[struct {
		Conflicts []struct {
			Kind        string `json:"kind"`
			ID          string `json:"id"`
			ReferenceID string `json:"referenceId"`
		} `json:"conflicts"`
	}](t, resp99)

	if len(conflicts99.Conflicts) != 2 {
		t.Fatalf("expected 2 conflicts for le-test-1, got %d: %+v", len(conflicts99.Conflicts), conflicts99.Conflicts)
	}

	// Missing and cross-tenant
	h.request("a", http.MethodGet, "/api/v1/brands/a/loyalty-exclusions/nonexistent/conflicts", "", "", http.StatusNotFound)
	h.request("b", http.MethodGet, "/api/v1/brands/b/loyalty-exclusions/le-test-1/conflicts", "", "", http.StatusNotFound)

	// 2. Row 105: Room class exclusion conflicts
	resp105 := h.request("a", http.MethodGet, "/api/v1/brands/a/room-class-exclusions/rce-test-1/conflicts", "", "", http.StatusOK)
	conflicts105 := decode[struct {
		Conflicts []struct {
			Kind        string `json:"kind"`
			ID          string `json:"id"`
			ReferenceID string `json:"referenceId"`
		} `json:"conflicts"`
	}](t, resp105)

	if len(conflicts105.Conflicts) != 2 {
		t.Fatalf("expected 2 conflicts for rce-test-1, got %d: %+v", len(conflicts105.Conflicts), conflicts105.Conflicts)
	}

	// 3. Row 2: Room class upgrade room class exclusions
	resp2 := h.request("a", http.MethodGet, "/api/v2/brands/a/room-class-upgrades/upg-e-1/room-class-exclusions", "", "", http.StatusOK)
	excl2 := decode[struct {
		Items []struct {
			ID          string `json:"id"`
			UpgradeID   string `json:"upgradeId"`
			ExclusionID string `json:"exclusionId"`
			Name        string `json:"name"`
		} `json:"items"`
	}](t, resp2)

	if len(excl2.Items) != 1 || excl2.Items[0].ExclusionID != "rce-test-1" || excl2.Items[0].Name != "Suite Exclusion" {
		t.Fatalf("unexpected row 2 exclusions: %+v", excl2.Items)
	}

	// 4. Row 4: Room class upgrade loyalty exclusions
	resp4 := h.request("a", http.MethodGet, "/api/v2/brands/a/room-class-upgrades/upg-e-1/loyalty-exclusions", "", "", http.StatusOK)
	excl4 := decode[struct {
		Items []struct {
			ID          string `json:"id"`
			UpgradeID   string `json:"upgradeId"`
			ExclusionID string `json:"exclusionId"`
			Name        string `json:"name"`
		} `json:"items"`
	}](t, resp4)

	if len(excl4.Items) != 1 || excl4.Items[0].ExclusionID != "le-test-1" || excl4.Items[0].Name != "VIP Exclusion" {
		t.Fatalf("unexpected row 4 exclusions: %+v", excl4.Items)
	}

	// 5. Row 73: Plan rate code room class exclusions
	resp73 := h.request("a", http.MethodGet, "/api/v3/brands/a/plans/p-excl-1/rate-codes/prc-e-1/room-class-exclusions", "", "", http.StatusOK)
	excl73 := decode[struct {
		Exclusions []struct {
			ID          string `json:"id"`
			PlanID      string `json:"planId"`
			RateCodeID  string `json:"rateCodeId"`
			ExclusionID string `json:"exclusionId"`
			Name        string `json:"name"`
		} `json:"exclusions"`
	}](t, resp73)

	if len(excl73.Exclusions) != 1 || excl73.Exclusions[0].ExclusionID != "rce-test-1" {
		t.Fatalf("unexpected row 73 exclusions: %+v", excl73.Exclusions)
	}

	// 6. Row 74: Plan rate code loyalty exclusions
	resp74 := h.request("a", http.MethodGet, "/api/v3/brands/a/plans/p-excl-1/rate-codes/prc-e-1/loyalty-exclusions", "", "", http.StatusOK)
	excl74 := decode[struct {
		Exclusions []struct {
			ID          string `json:"id"`
			PlanID      string `json:"planId"`
			RateCodeID  string `json:"rateCodeId"`
			ExclusionID string `json:"exclusionId"`
			Name        string `json:"name"`
		} `json:"exclusions"`
	}](t, resp74)

	if len(excl74.Exclusions) != 1 || excl74.Exclusions[0].ExclusionID != "le-test-1" {
		t.Fatalf("unexpected row 74 exclusions: %+v", excl74.Exclusions)
	}
}

func TestM3_DistinctAndValues_Rows9_14_38_49(t *testing.T) {
	h := startHotel(t, nil)

	// Seed for Row 9 (upgrade + rank)
	h.seed(`INSERT INTO public.room_class_upgrades (tenant, id, name, position, active, payload, updated_at)
		VALUES ('a', 'upg-d-1', 'Upgrade Distinct', 1, true, '{}'::jsonb, now())`)
	h.seed(`INSERT INTO public.room_class_upgrade_ranks (tenant, id, upgrade_id, rank_order, room_class_code, updated_at)
		VALUES ('a', 'rank-d-1', 'upg-d-1', 1, 'STE', now()),
		       ('a', 'rank-d-2', 'upg-d-1', 2, 'DLX', now())`)

	// 1. Row 9: distinct column values for upgrade
	resp9 := h.request("a", http.MethodGet, "/api/v2/brands/a/room-class-upgrades/imports/runs/upg-d-1", "", "", http.StatusOK)
	vals9 := decode[struct {
		Values []string `json:"values"`
	}](t, resp9)

	if len(vals9.Values) != 2 {
		t.Fatalf("expected 2 distinct values for row 9, got %d: %v", len(vals9.Values), vals9.Values)
	}

	// Seed for Row 38 (forecasts + periods)
	h.seed(`INSERT INTO public.forecasts (tenant, id, name, status, horizon_days, updated_at)
		VALUES ('a', 'fc-m3-1', 'M3 Forecast', 'published', 30, now())`)
	h.seed(`INSERT INTO public.forecast_periods (tenant, id, forecast_id, starts_on, ends_on, multiplier)
		VALUES ('a', 'fcp-1', 'fc-m3-1', '2026-06-01', '2026-06-15', 1.25),
		       ('a', 'fcp-2', 'fc-m3-1', '2026-06-16', '2026-06-30', 1.50)`)

	// 2. Row 38: distinct values for forecast
	resp38 := h.request("a", http.MethodGet, "/api/v1/brands/a/forecasts/history/fc-m3-1", "", "", http.StatusOK)
	vals38 := decode[struct {
		Values []string `json:"values"`
	}](t, resp38)

	if len(vals38.Values) != 2 {
		t.Fatalf("expected 2 distinct values for row 38, got %d: %v", len(vals38.Values), vals38.Values)
	}

	// Seed for Row 49 (guest segments + criteria)
	h.seed(`INSERT INTO public.guest_segments (tenant, id, name, active, updated_at)
		VALUES ('a', 'gs-1', 'Loyal Guests', true, now())`)
	h.seed(`INSERT INTO public.guest_segment_criteria (tenant, id, segment_id, criterion_key, criterion_value)
		VALUES ('a', 'gsc-1', 'gs-1', 'tier', 'gold'),
		       ('a', 'gsc-2', 'gs-1', 'region', 'EU')`)

	// 3. Row 49: guest segments with criteria
	resp49 := h.request("a", http.MethodGet, "/api/v1/brands/a/early-booking-rules/guest-segments", "", "", http.StatusOK)
	segs49 := decode[struct {
		Segments []struct {
			ID       string `json:"id"`
			Name     string `json:"name"`
			Criteria []struct {
				Key   string `json:"key"`
				Value string `json:"value"`
			} `json:"criteria"`
		} `json:"segments"`
	}](t, resp49)

	if len(segs49.Segments) != 1 || len(segs49.Segments[0].Criteria) != 2 {
		t.Fatalf("unexpected segments: %+v", segs49.Segments)
	}

	// 4. Row 14: room class upgrades quote missing returns 404
	h.request("a", http.MethodGet, "/api/v2/brands/a/room-class-upgrades-quote/nonexistent", "", "", http.StatusNotFound)
}
