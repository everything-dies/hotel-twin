package integration

import (
	"encoding/json"
	"net/http"
	"testing"

	"example.com/hotel-twin/lib/plan"
)

func TestM2_PlansDetail_Row61(t *testing.T) {
	h := startHotel(t, nil)

	h.seed(`INSERT INTO public.plans (tenant, id, name, status, rate_code_hash, updated_at)
		VALUES ('a', 'plan-std', 'Standard Plan', 'active', 'hash-1', now())
		ON CONFLICT DO NOTHING`)
	h.seed(`INSERT INTO public.plan_rate_codes (tenant, id, plan_id, code, currency, base_cents, updated_at)
		VALUES ('a', 'prc-1', 'plan-std', 'STD', 'EUR', 10000, now()),
		       ('a', 'prc-2', 'plan-std', 'DLX', 'EUR', 15000, now())
		ON CONFLICT DO NOTHING`)

	// 1. Success read
	resp := h.request("reader", http.MethodGet, "/api/v1/brands/a/plans/plan-std", "", "", http.StatusOK)
	detail := decode[struct {
		ID        string          `json:"id"`
		Name      string          `json:"name"`
		Status    string          `json:"status"`
		RateCodes []plan.RateCode `json:"rateCodes"`
	}](t, resp)

	if detail.ID != "plan-std" || detail.Name != "Standard Plan" || detail.Status != "active" {
		t.Fatalf("unexpected plan: %+v", detail)
	}
	if len(detail.RateCodes) != 2 || detail.RateCodes[0].Code != "DLX" || detail.RateCodes[1].Code != "STD" {
		t.Fatalf("unexpected rate codes: %+v", detail.RateCodes)
	}

	// 2. Missing item 404
	h.request("reader", http.MethodGet, "/api/v1/brands/a/plans/nonexistent", "", "", http.StatusNotFound)

	// 3. Cross-tenant 404 isolation
	h.request("b", http.MethodGet, "/api/v1/brands/b/plans/plan-std", "", "", http.StatusNotFound)
}

func TestM2_PlanChangeRequests_ParentCheck_Row66(t *testing.T) {
	h := startHotel(t, nil)

	h.seed(`INSERT INTO public.plans (tenant, id, name, status, rate_code_hash, updated_at)
		VALUES ('a', 'plan-cr', 'Plan With Change Request', 'draft', 'hash-cr', now()),
		       ('a', 'plan-nocr', 'Plan Without Change Request', 'active', 'hash-nocr', now())
		ON CONFLICT DO NOTHING`)
	h.seed(`INSERT INTO public.plan_change_requests (tenant, id, plan_id, summary, status, updated_at)
		VALUES ('a', 'cr-1', 'plan-cr', 'Seasonal rate adjustment', 'pending', now())
		ON CONFLICT DO NOTHING`)

	// 1. Success when parent plan exists and change request exists
	resp := h.request("reader", http.MethodGet, "/api/v1/brands/a/plans/plan-cr/change-requests", "", "", http.StatusOK)
	cr := decode[struct {
		ID      string `json:"id"`
		PlanID  string `json:"planId"`
		Summary string `json:"summary"`
		Status  string `json:"status"`
	}](t, resp)

	if cr.ID != "cr-1" || cr.PlanID != "plan-cr" || cr.Summary != "Seasonal rate adjustment" || cr.Status != "pending" {
		t.Fatalf("unexpected change request: %+v", cr)
	}

	// 2. Parent plan exists, but NO change request exists -> 404
	h.request("reader", http.MethodGet, "/api/v1/brands/a/plans/plan-nocr/change-requests", "", "", http.StatusNotFound)

	// 3. Parent plan does NOT exist -> 404
	h.request("reader", http.MethodGet, "/api/v1/brands/a/plans/nonexistent/change-requests", "", "", http.StatusNotFound)

	// 4. Cross-tenant 404 isolation
	h.request("b", http.MethodGet, "/api/v1/brands/b/plans/plan-cr/change-requests", "", "", http.StatusNotFound)
}

func TestM2_PlanV3_MealPackageRunsMirror_Row72(t *testing.T) {
	h := startHotel(t, nil)

	h.seed(`INSERT INTO public.plans (tenant, id, name, status, rate_code_hash, updated_at)
		VALUES ('a', 'plan-v3', 'V3 Plan', 'active', 'hash-v3', now())
		ON CONFLICT DO NOTHING`)
	h.seed(`INSERT INTO public.plan_rate_codes (tenant, id, plan_id, code, currency, base_cents, updated_at)
		VALUES ('a', 'prc-v3-1', 'plan-v3', 'ALL-IN', 'EUR', 25000, now())
		ON CONFLICT DO NOTHING`)
	h.seed(`INSERT INTO public.meal_package_runs (tenant, id, plan_id, status, enrolled, result_payload, updated_at)
		VALUES ('a', 'mpr-1', 'plan-v3', 'completed', true, '{"package": "breakfast-plus"}'::jsonb, now()),
		       ('a', 'mpr-2', 'plan-v3', 'pending', false, NULL, now())
		ON CONFLICT DO NOTHING`)

	resp := h.request("reader", http.MethodGet, "/api/v3/brands/a/plans/plan-v3", "", "", http.StatusOK)
	detail := decode[struct {
		ID           string          `json:"id"`
		Name         string          `json:"name"`
		Status       string          `json:"status"`
		RateCodes    []plan.RateCode `json:"rateCodes"`
		MealPackages []struct {
			ID            string          `json:"id"`
			Status        string          `json:"status"`
			Enrolled      bool            `json:"enrolled"`
			ResultPayload json.RawMessage `json:"resultPayload"`
		} `json:"mealPackages"`
	}](t, resp)

	if detail.ID != "plan-v3" || len(detail.RateCodes) != 1 || len(detail.MealPackages) != 2 {
		t.Fatalf("unexpected v3 plan detail: %+v", detail)
	}
	if detail.MealPackages[0].ID != "mpr-1" || !detail.MealPackages[0].Enrolled {
		t.Fatalf("unexpected meal package run 0: %+v", detail.MealPackages[0])
	}

	// Missing item 404
	h.request("reader", http.MethodGet, "/api/v3/brands/a/plans/nonexistent", "", "", http.StatusNotFound)

	// Cross-tenant isolation
	h.request("b", http.MethodGet, "/api/v3/brands/b/plans/plan-v3", "", "", http.StatusNotFound)
}

func TestM2_ControlRulesSingleton_Row93(t *testing.T) {
	h := startHotel(t, nil)

	h.seed(`INSERT INTO public.control_rules (tenant, id, payload, updated_at)
		VALUES ('a', 'default', '{"maxStayNights": 30, "autoReleaseHours": 48}'::jsonb, now())
		ON CONFLICT DO NOTHING`)

	// Tenant 'a' has control_rules singleton
	resp := h.request("reader", http.MethodGet, "/api/v1/brands/a/control-rules", "", "", http.StatusOK)
	rules := decode[struct {
		ID      string          `json:"id"`
		Payload json.RawMessage `json:"payload"`
	}](t, resp)

	if rules.ID != "default" {
		t.Fatalf("unexpected control rules ID: %s", rules.ID)
	}
	var payloadMap map[string]any
	if err := json.Unmarshal(rules.Payload, &payloadMap); err != nil || payloadMap["maxStayNights"] != float64(30) {
		t.Fatalf("unexpected control rules payload: %s", rules.Payload)
	}

	// Tenant 'b' has no control_rules -> 404
	h.request("b", http.MethodGet, "/api/v1/brands/b/control-rules", "", "", http.StatusNotFound)
}

func TestM2_RuleAndChildrenDetail(t *testing.T) {
	h := startHotel(t, nil)

	// 1. Late check out rules + tiers (Row 110)
	h.seed(`INSERT INTO public.late_check_out_rules (tenant, id, name, active, updated_at)
		VALUES ('a', 'lco-1', 'Standard Late Checkout', true, now())`)
	h.seed(`INSERT INTO public.late_check_out_rule_tiers (tenant, id, rule_id, checkout_hour, fee_cents)
		VALUES ('a', 'lcot-1', 'lco-1', 14, 2500), ('a', 'lcot-2', 'lco-1', 16, 5000)`)

	respLco := h.request("reader", http.MethodGet, "/api/v1/brands/a/late-check-out-rules/lco-1", "", "", http.StatusOK)
	lco := decode[struct {
		ID    string `json:"id"`
		Name  string `json:"name"`
		Tiers []struct {
			CheckoutHour int32 `json:"checkoutHour"`
			FeeCents     int64 `json:"feeCents"`
		} `json:"tiers"`
	}](t, respLco)
	if lco.ID != "lco-1" || len(lco.Tiers) != 2 || lco.Tiers[0].CheckoutHour != 14 {
		t.Fatalf("unexpected late checkout rule: %+v", lco)
	}

	// 2. Member discount rules + waivers (Row 116)
	h.seed(`INSERT INTO public.member_discount_rules (tenant, id, name, discount_bps, active, updated_at)
		VALUES ('a', 'mdr-1', 'Gold Member Discount', 1500, true, now())`)
	h.seed(`INSERT INTO public.member_discount_waivers (tenant, id, rule_id, tier_code, waiver_bps)
		VALUES ('a', 'mdw-1', 'mdr-1', 'PLATINUM', 500)`)

	respMdr := h.request("reader", http.MethodGet, "/api/v1/brands/a/member-discount-rules/mdr-1", "", "", http.StatusOK)
	mdr := decode[struct {
		ID      string `json:"id"`
		Name    string `json:"name"`
		Waivers []struct {
			TierCode  string `json:"tierCode"`
			WaiverBps int32  `json:"waiverBps"`
		} `json:"waivers"`
	}](t, respMdr)
	if mdr.ID != "mdr-1" || len(mdr.Waivers) != 1 || mdr.Waivers[0].TierCode != "PLATINUM" {
		t.Fatalf("unexpected member discount rule: %+v", mdr)
	}

	// 3. Loyalty exclusions + current version (Row 100)
	h.seed(`INSERT INTO public.loyalty_exclusions (tenant, id, name, current_version_id, updated_at)
		VALUES ('a', 'lex-1', 'VIP Exclusion', NULL, now())`)
	h.seed(`INSERT INTO public.loyalty_exclusion_versions (tenant, id, exclusion_id, revision, payload, created_at)
		VALUES ('a', 'lexv-1', 'lex-1', 1, '{"tiers": ["BRONZE"]}'::jsonb, now())`)
	h.seed(`UPDATE public.loyalty_exclusions SET current_version_id = 'lexv-1' WHERE id = 'lex-1'`)

	respLex := h.request("reader", http.MethodGet, "/api/v1/brands/a/loyalty-exclusions/lex-1", "", "", http.StatusOK)
	lex := decode[struct {
		ID        string `json:"id"`
		Name      string `json:"name"`
		VersionID string `json:"versionId"`
		Revision  int32  `json:"revision"`
	}](t, respLex)
	if lex.ID != "lex-1" || lex.VersionID != "lexv-1" || lex.Revision != 1 {
		t.Fatalf("unexpected loyalty exclusion: %+v", lex)
	}

	// 4. Room class upgrades + ranks (Row 6)
	h.seed(`INSERT INTO public.room_class_upgrades (tenant, id, name, position, active, payload, updated_at)
		VALUES ('a', 'rcu-1', 'Standard to Deluxe', 1, true, '{}'::jsonb, now())`)
	h.seed(`INSERT INTO public.room_class_upgrade_ranks (tenant, id, upgrade_id, rank_order, room_class_code, updated_at)
		VALUES ('a', 'rcur-1', 'rcu-1', 1, 'STD', now()), ('a', 'rcur-2', 'rcu-1', 2, 'DLX', now())`)

	respRcu := h.request("reader", http.MethodGet, "/api/v2/brands/a/room-class-upgrades/rcu-1", "", "", http.StatusOK)
	rcu := decode[struct {
		ID    string   `json:"id"`
		Name  string   `json:"name"`
		Ranks []string `json:"ranks"`
	}](t, respRcu)
	if rcu.ID != "rcu-1" || len(rcu.Ranks) != 2 || rcu.Ranks[0] != "STD" || rcu.Ranks[1] != "DLX" {
		t.Fatalf("unexpected room class upgrade: %+v", rcu)
	}

	// 5. Upgrade prices + items (Row 195)
	h.seed(`INSERT INTO public.upgrade_prices (tenant, id, name, currency, updated_at)
		VALUES ('a', 'up-1', 'Summer Upgrades', 'EUR', now())`)
	h.seed(`INSERT INTO public.upgrade_price_items (tenant, id, upgrade_price_id, room_class_code, stay_date, amount_cents)
		VALUES ('a', 'upi-1', 'up-1', 'DLX', '2026-07-01', 5000)`)

	respUp := h.request("reader", http.MethodGet, "/api/v1/brands/a/upgrade-prices/up-1", "", "", http.StatusOK)
	up := decode[struct {
		ID    string `json:"id"`
		Name  string `json:"name"`
		Items []struct {
			RoomClassCode string `json:"roomClassCode"`
			StayDate      string `json:"stayDate"`
			AmountCents   int64  `json:"amountCents"`
		} `json:"items"`
	}](t, respUp)
	if up.ID != "up-1" || len(up.Items) != 1 || up.Items[0].AmountCents != 5000 {
		t.Fatalf("unexpected upgrade price: %+v", up)
	}

	// 6. Forecasts + periods (Row 33)
	h.seed(`INSERT INTO public.forecasts (tenant, id, name, status, horizon_days, updated_at)
		VALUES ('a', 'fc-1', 'Q3 Forecast', 'published', 90, now())`)
	h.seed(`INSERT INTO public.forecast_periods (tenant, id, forecast_id, starts_on, ends_on, multiplier)
		VALUES ('a', 'fcp-1', 'fc-1', '2026-07-01', '2026-09-30', 1.25)`)

	respFc := h.request("reader", http.MethodGet, "/api/v1/brands/a/forecasts/fc-1", "", "", http.StatusOK)
	fc := decode[struct {
		ID      string `json:"id"`
		Name    string `json:"name"`
		Periods []struct {
			StartsOn   string `json:"startsOn"`
			EndsOn     string `json:"endsOn"`
			Multiplier string `json:"multiplier"`
		} `json:"periods"`
	}](t, respFc)
	if fc.ID != "fc-1" || len(fc.Periods) != 1 || fc.Periods[0].StartsOn != "2026-07-01" {
		t.Fatalf("unexpected forecast: %+v", fc)
	}

	// 7. Weekend rules + tiers (Row 145)
	h.seed(`INSERT INTO public.weekend_rules (tenant, id, name, active, updated_at)
		VALUES ('a', 'wr-1', 'Friday Saturday Surcharge', true, now())`)
	h.seed(`INSERT INTO public.weekend_rule_tiers (tenant, id, rule_id, weekday, surcharge_bps)
		VALUES ('a', 'wrt-1', 'wr-1', 5, 2000), ('a', 'wrt-2', 'wr-1', 6, 2500)`)

	respWr := h.request("reader", http.MethodGet, "/api/v1/brands/a/weekend-rules/wr-1", "", "", http.StatusOK)
	wr := decode[struct {
		ID    string `json:"id"`
		Name  string `json:"name"`
		Tiers []struct {
			Weekday      int32 `json:"weekday"`
			SurchargeBps int32 `json:"surchargeBps"`
		} `json:"tiers"`
	}](t, respWr)
	if wr.ID != "wr-1" || len(wr.Tiers) != 2 || wr.Tiers[0].Weekday != 5 {
		t.Fatalf("unexpected weekend rule: %+v", wr)
	}

	// 8. Resort levies + revisions v1 & v2 (Rows 170, 176)
	h.seed(`INSERT INTO public.resort_levies (tenant, id, name, rate_bps, active, updated_at)
		VALUES ('a', 'rl-1', 'City Eco Tax', 500, true, now())`)
	h.seed(`INSERT INTO public.resort_levy_revisions (tenant, id, levy_id, revision, rate_bps, effective_on)
		VALUES ('a', 'rlr-1', 'rl-1', 1, 500, '2026-01-01')`)

	respRl1 := h.request("reader", http.MethodGet, "/api/v1/brands/a/resort-levies/rl-1", "", "", http.StatusOK)
	rl1 := decode[struct {
		ID        string `json:"id"`
		RateBps   int32  `json:"rateBps"`
		Revisions []struct {
			Revision int32 `json:"revision"`
		} `json:"revisions"`
	}](t, respRl1)
	if rl1.ID != "rl-1" || len(rl1.Revisions) != 1 {
		t.Fatalf("unexpected resort levy v1: %+v", rl1)
	}

	respRl2 := h.request("reader", http.MethodGet, "/api/v2/brands/a/resort-levies/rl-1", "", "", http.StatusOK)
	rl2 := decode[struct {
		ID string `json:"id"`
	}](t, respRl2)
	if rl2.ID != "rl-1" {
		t.Fatalf("unexpected resort levy v2: %+v", rl2)
	}

	// 9. Early booking rules + waivers (Row 185)
	h.seed(`INSERT INTO public.early_booking_rules (tenant, id, name, lead_days, discount_bps, active, updated_at)
		VALUES ('a', 'ebr-1', 'Early Bird 60 Days', 60, 1000, true, now())`)
	h.seed(`INSERT INTO public.early_booking_waivers (tenant, id, rule_id, room_class_code, waiver_bps)
		VALUES ('a', 'ebw-1', 'ebr-1', 'STE', 200)`)

	respEbr := h.request("reader", http.MethodGet, "/api/v1/brands/a/early-booking-rules/ebr-1", "", "", http.StatusOK)
	ebr := decode[struct {
		ID       string `json:"id"`
		LeadDays int32  `json:"leadDays"`
		Waivers  []struct {
			RoomClassCode string `json:"roomClassCode"`
		} `json:"waivers"`
	}](t, respEbr)
	if ebr.ID != "ebr-1" || ebr.LeadDays != 60 || len(ebr.Waivers) != 1 {
		t.Fatalf("unexpected early booking rule: %+v", ebr)
	}

	// 10. Trials + variants (Row 226)
	h.seed(`INSERT INTO public.trials (tenant, id, name, status, updated_at)
		VALUES ('a', 'tr-1', 'Homepage Hero Trial', 'running', now())`)
	h.seed(`INSERT INTO public.trial_variants (tenant, id, trial_id, code, weight, priority, updated_at)
		VALUES ('a', 'trv-1', 'tr-1', 'A', 50, 1, now()), ('a', 'trv-2', 'tr-1', 'B', 50, 2, now())`)

	respTr := h.request("reader", http.MethodGet, "/api/v2/brands/a/trials/tr-1", "", "", http.StatusOK)
	tr := decode[struct {
		ID       string `json:"id"`
		Status   string `json:"status"`
		Variants []struct {
			Code string `json:"code"`
		} `json:"variants"`
	}](t, respTr)
	if tr.ID != "tr-1" || len(tr.Variants) != 2 {
		t.Fatalf("unexpected trial: %+v", tr)
	}

	// 11. Room upgrade options (Row 191)
	h.seed(`INSERT INTO public.room_upgrade_options (tenant, id, code, position, board_cents, child_discount_bps, updated_at)
		VALUES ('a', 'ruo-1', 'SUITE-UP', 1, 4000, 500, now())`)

	respRuo := h.request("reader", http.MethodGet, "/api/desk/v1/a/room-upgrade-options/ruo-1", "", "", http.StatusOK)
	ruo := decode[struct {
		ID         string `json:"id"`
		Code       string `json:"code"`
		BoardCents int64  `json:"boardCents"`
	}](t, respRuo)
	if ruo.ID != "ruo-1" || ruo.BoardCents != 4000 {
		t.Fatalf("unexpected room upgrade option: %+v", ruo)
	}
}

func TestM2_SoftDeletedRules_404(t *testing.T) {
	h := startHotel(t, nil)

	// Cleaning board rules (Row 140)
	h.seed(`INSERT INTO public.cleaning_board_rules (tenant, id, name, fee_cents, active, updated_at)
		VALUES ('a', 'cbr-active', 'Active Cleaning', 1500, true, now()),
		       ('a', 'cbr-deleted', 'Deleted Cleaning', 1500, false, now())
		ON CONFLICT DO NOTHING`)

	h.request("reader", http.MethodGet, "/api/v1/brands/a/cleaning-board-rules/cbr-active", "", "", http.StatusOK)
	h.request("reader", http.MethodGet, "/api/v1/brands/a/cleaning-board-rules/cbr-deleted", "", "", http.StatusNotFound)

	// Breakfast board rules (Row 156)
	h.seed(`INSERT INTO public.breakfast_board_rules (tenant, id, name, fee_cents, active, updated_at)
		VALUES ('a', 'bbr-active', 'Active Breakfast', 2000, true, now()),
		       ('a', 'bbr-deleted', 'Deleted Breakfast', 2000, false, now())
		ON CONFLICT DO NOTHING`)

	h.request("reader", http.MethodGet, "/api/v1/brands/a/breakfast-board-rules/bbr-active", "", "", http.StatusOK)
	h.request("reader", http.MethodGet, "/api/v1/brands/a/breakfast-board-rules/bbr-deleted", "", "", http.StatusNotFound)

	// Service board rules (Row 164)
	h.seed(`INSERT INTO public.service_board_rules (tenant, id, name, fee_cents, active, updated_at)
		VALUES ('a', 'sbr-active', 'Active Service', 3000, true, now()),
		       ('a', 'sbr-deleted', 'Deleted Service', 3000, false, now())
		ON CONFLICT DO NOTHING`)

	h.request("reader", http.MethodGet, "/api/v1/brands/a/service-board-rules/sbr-active", "", "", http.StatusOK)
	h.request("reader", http.MethodGet, "/api/v1/brands/a/service-board-rules/sbr-deleted", "", "", http.StatusNotFound)

	// Linen board rules (Row 179)
	h.seed(`INSERT INTO public.linen_board_rules (tenant, id, name, fee_cents, active, updated_at)
		VALUES ('a', 'lbr-active', 'Active Linen', 1000, true, now()),
		       ('a', 'lbr-deleted', 'Deleted Linen', 1000, false, now())
		ON CONFLICT DO NOTHING`)

	h.request("reader", http.MethodGet, "/api/v1/brands/a/linen-board-rules/lbr-active", "", "", http.StatusOK)
	h.request("reader", http.MethodGet, "/api/v1/brands/a/linen-board-rules/lbr-deleted", "", "", http.StatusNotFound)
}
