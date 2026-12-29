package integration

import (
	"encoding/json"
	"net/http"
	"testing"
)

func TestM4_RuleListsWithTiersAndWaivers(t *testing.T) {
	h := startHotel(t, nil)

	// 1. Late check out rules (Row 111)
	h.seed(`INSERT INTO public.late_check_out_rules (tenant, id, name, active, updated_at)
		VALUES ('a', 'lco-1', 'Standard Late Checkout', true, now()),
		       ('b', 'lco-b', 'Tenant B Late Checkout', true, now())`)
	h.seed(`INSERT INTO public.late_check_out_rule_tiers (tenant, id, rule_id, checkout_hour, fee_cents)
		VALUES ('a', 'lcot-1', 'lco-1', 14, 2500),
		       ('a', 'lcot-2', 'lco-1', 16, 5000),
		       ('b', 'lcot-b', 'lco-b', 15, 3000)`)

	resp111 := h.request("a", http.MethodGet, "/api/v1/brands/a/late-check-out-rules", "", "", http.StatusOK)
	lcoList := decode[struct {
		Rules []struct {
			ID     string `json:"id"`
			Name   string `json:"name"`
			Active bool   `json:"active"`
			Tiers  []struct {
				CheckoutHour int32 `json:"checkoutHour"`
				FeeCents     int64 `json:"feeCents"`
			} `json:"tiers"`
		} `json:"rules"`
		Truncated bool `json:"truncated"`
	}](t, resp111)

	if len(lcoList.Rules) != 1 || lcoList.Rules[0].ID != "lco-1" || len(lcoList.Rules[0].Tiers) != 2 {
		t.Fatalf("unexpected late check out rules: %+v", lcoList)
	}
	if lcoList.Rules[0].Tiers[0].CheckoutHour != 14 || lcoList.Rules[0].Tiers[1].FeeCents != 5000 {
		t.Fatalf("unexpected tiers: %+v", lcoList.Rules[0].Tiers)
	}

	// Cross-tenant isolation
	resp111B := h.request("b", http.MethodGet, "/api/v1/brands/b/late-check-out-rules", "", "", http.StatusOK)
	lcoListB := decode[struct {
		Rules []struct {
			ID string `json:"id"`
		} `json:"rules"`
	}](t, resp111B)
	if len(lcoListB.Rules) != 1 || lcoListB.Rules[0].ID != "lco-b" {
		t.Fatalf("unexpected tenant b rules: %+v", lcoListB)
	}

	// 2. Member discount rules (Row 115)
	h.seed(`INSERT INTO public.member_discount_rules (tenant, id, name, discount_bps, active, updated_at)
		VALUES ('a', 'mdr-1', 'VIP Discount', 1500, true, now())`)
	h.seed(`INSERT INTO public.member_discount_waivers (tenant, id, rule_id, tier_code, waiver_bps)
		VALUES ('a', 'mdw-1', 'mdr-1', 'GOLD', 500)`)

	resp115 := h.request("a", http.MethodGet, "/api/v1/brands/a/member-discount-rules", "", "", http.StatusOK)
	mdrList := decode[struct {
		Rules []struct {
			ID          string `json:"id"`
			DiscountBps int32  `json:"discountBps"`
			Waivers     []struct {
				TierCode  string `json:"tierCode"`
				WaiverBps int32  `json:"waiverBps"`
			} `json:"waivers"`
		} `json:"rules"`
	}](t, resp115)

	if len(mdrList.Rules) != 1 || mdrList.Rules[0].DiscountBps != 1500 || len(mdrList.Rules[0].Waivers) != 1 {
		t.Fatalf("unexpected member discount rules: %+v", mdrList)
	}

	// 3. Nonrefundable rules (Row 127)
	h.seed(`INSERT INTO public.nonrefundable_rules (tenant, id, name, discount_bps, active, updated_at)
		VALUES ('a', 'nr-1', 'Advance Purchase', 1000, true, now())`)
	h.seed(`INSERT INTO public.nonrefundable_waivers (tenant, id, rule_id, channel_code, note)
		VALUES ('a', 'nrw-1', 'nr-1', 'DIRECT', 'Direct booking waiver')`)

	resp127 := h.request("a", http.MethodGet, "/api/v1/brands/a/nonrefundable-rules", "", "", http.StatusOK)
	nrList := decode[struct {
		Rules []struct {
			ID      string `json:"id"`
			Waivers []struct {
				ChannelCode string `json:"channelCode"`
				Note        string `json:"note"`
			} `json:"waivers"`
		} `json:"rules"`
	}](t, resp127)

	if len(nrList.Rules) != 1 || len(nrList.Rules[0].Waivers) != 1 || nrList.Rules[0].Waivers[0].ChannelCode != "DIRECT" {
		t.Fatalf("unexpected nonrefundable rules: %+v", nrList)
	}

	// 4. Extra child board rules (Row 133)
	h.seed(`INSERT INTO public.child_ages (tenant, id, label, min_age, max_age, updated_at)
		VALUES ('a', 'infant', 'Infant', 0, 2, now())`)
	h.seed(`INSERT INTO public.extra_child_board_rules (tenant, id, name, fee_cents, active, updated_at)
		VALUES ('a', 'ecb-1', 'Extra Child Surcharge', 1500, true, now())`)
	h.seed(`INSERT INTO public.extra_child_board_waivers (tenant, id, rule_id, child_age_id, waived)
		VALUES ('a', 'ecbw-1', 'ecb-1', 'infant', true)`)

	resp133 := h.request("a", http.MethodGet, "/api/v1/brands/a/extra-child-board-rules", "", "", http.StatusOK)
	ecbList := decode[struct {
		Rules []struct {
			ID       string `json:"id"`
			FeeCents int64  `json:"feeCents"`
			Waivers  []struct {
				ChildAgeID string `json:"childAgeId"`
				Waived     bool   `json:"waived"`
			} `json:"waivers"`
		} `json:"rules"`
	}](t, resp133)

	if len(ecbList.Rules) != 1 || ecbList.Rules[0].FeeCents != 1500 || len(ecbList.Rules[0].Waivers) != 1 {
		t.Fatalf("unexpected extra child board rules: %+v", ecbList)
	}

	// 5. Weekend rules v1 & v2 (Rows 144 & 149)
	h.seed(`INSERT INTO public.weekend_rules (tenant, id, name, active, updated_at)
		VALUES ('a', 'wr-1', 'Friday Saturday Surcharge', true, now())`)
	h.seed(`INSERT INTO public.weekend_rule_tiers (tenant, id, rule_id, weekday, surcharge_bps)
		VALUES ('a', 'wrt-1', 'wr-1', 5, 2000),
		       ('a', 'wrt-2', 'wr-1', 6, 2500)`)

	resp144 := h.request("a", http.MethodGet, "/api/v1/brands/a/weekend-rules", "", "", http.StatusOK)
	wrList1 := decode[struct {
		Rules []struct {
			ID    string `json:"id"`
			Tiers []struct {
				Weekday      int32 `json:"weekday"`
				SurchargeBps int32 `json:"surchargeBps"`
			} `json:"tiers"`
		} `json:"rules"`
	}](t, resp144)

	resp149 := h.request("a", http.MethodGet, "/api/v2/brands/a/weekend-rules", "", "", http.StatusOK)
	wrList2 := decode[struct {
		Rules []struct {
			ID    string `json:"id"`
			Tiers []struct {
				Weekday      int32 `json:"weekday"`
				SurchargeBps int32 `json:"surchargeBps"`
			} `json:"tiers"`
		} `json:"rules"`
	}](t, resp149)

	if len(wrList1.Rules) != 1 || len(wrList1.Rules[0].Tiers) != 2 || len(wrList2.Rules) != 1 {
		t.Fatalf("unexpected weekend rules: v1=%+v v2=%+v", wrList1, wrList2)
	}

	// 6. Pet boarding board rules (Row 152)
	h.seed(`INSERT INTO public.pet_types (tenant, id, name, code, updated_at)
		VALUES ('a', 'dog', 'Dog', 'DOG', now())`)
	h.seed(`INSERT INTO public.pet_boarding_board_rules (tenant, id, name, active, updated_at)
		VALUES ('a', 'pb-1', 'Pet Boarding Standard', true, now())`)
	h.seed(`INSERT INTO public.pet_boarding_board_tiers (tenant, id, rule_id, pet_type_id, fee_cents)
		VALUES ('a', 'pbt-1', 'pb-1', 'dog', 3500)`)

	resp152 := h.request("a", http.MethodGet, "/api/v1/brands/a/pet-boarding-board-rules", "", "", http.StatusOK)
	pbList := decode[struct {
		Rules []struct {
			ID    string `json:"id"`
			Tiers []struct {
				PetTypeID string `json:"petTypeId"`
				FeeCents  int64  `json:"feeCents"`
			} `json:"tiers"`
		} `json:"rules"`
	}](t, resp152)

	if len(pbList.Rules) != 1 || len(pbList.Rules[0].Tiers) != 1 || pbList.Rules[0].Tiers[0].FeeCents != 3500 {
		t.Fatalf("unexpected pet boarding board rules: %+v", pbList)
	}

	// 7. Early booking rules v1 & v2 (Rows 184 & 183)
	h.seed(`INSERT INTO public.early_booking_rules (tenant, id, name, lead_days, discount_bps, active, updated_at)
		VALUES ('a', 'ebr-1', 'Early Bird 30', 30, 1000, true, now())`)
	h.seed(`INSERT INTO public.early_booking_waivers (tenant, id, rule_id, room_class_code, waiver_bps)
		VALUES ('a', 'ebw-1', 'ebr-1', 'STE', 200)`)

	resp184 := h.request("a", http.MethodGet, "/api/v1/brands/a/early-booking-rules", "", "", http.StatusOK)
	ebList1 := decode[struct {
		Rules []struct {
			ID       string `json:"id"`
			LeadDays int32  `json:"leadDays"`
			Waivers  []struct {
				RoomClassCode string `json:"roomClassCode"`
			} `json:"waivers"`
		} `json:"rules"`
	}](t, resp184)

	resp183 := h.request("a", http.MethodGet, "/api/v2/brands/a/early-booking-rules", "", "", http.StatusOK)
	ebList2 := decode[struct {
		Rules []struct {
			ID       string `json:"id"`
			LeadDays int32  `json:"leadDays"`
		} `json:"rules"`
	}](t, resp183)

	if len(ebList1.Rules) != 1 || ebList1.Rules[0].LeadDays != 30 || len(ebList1.Rules[0].Waivers) != 1 || len(ebList2.Rules) != 1 {
		t.Fatalf("unexpected early booking rules: v1=%+v v2=%+v", ebList1, ebList2)
	}
}

func TestM4_CancellationPoliciesV2_Row126(t *testing.T) {
	h := startHotel(t, nil)

	h.seed(`INSERT INTO public.cancellation_policies (tenant, id, name, cutoff_hours, penalty_bps, active, updated_at)
		VALUES ('a', 'cp-v2-1', 'Flexible Policy', 24, 1000, true, now()),
		       ('a', 'cp-v2-2', 'Strict Policy', 72, 5000, true, now()),
		       ('b', 'cp-v2-b', 'Tenant B Policy', 48, 2500, true, now())`)

	h.seed(`INSERT INTO public.plans (tenant, id, name, status, rate_code_hash, updated_at)
		VALUES ('a', 'plan-cp-1', 'Plan One', 'active', 'hash-1', now()),
		       ('a', 'plan-cp-2', 'Plan Two', 'active', 'hash-2', now())`)

	h.seed(`INSERT INTO public.plan_rule_links (tenant, id, plan_id, rule_kind, rule_id)
		VALUES ('a', 'prl-cp-1', 'plan-cp-1', 'cancellation-policy', 'cp-v2-1'),
		       ('a', 'prl-cp-2', 'plan-cp-2', 'cancellation-policy', 'cp-v2-1')`)

	resp := h.request("a", http.MethodGet, "/api/v2/brands/a/cancellation-policies", "", "", http.StatusOK)
	list := decode[struct {
		Policies []struct {
			ID          string `json:"id"`
			Name        string `json:"name"`
			CutoffHours int32  `json:"cutoffHours"`
			PenaltyBps  int32  `json:"penaltyBps"`
			Active      bool   `json:"active"`
			PlansCount  int    `json:"plansCount"`
		} `json:"policies"`
		Truncated bool `json:"truncated"`
	}](t, resp)

	if len(list.Policies) != 2 {
		t.Fatalf("expected 2 policies for tenant a, got %d: %+v", len(list.Policies), list.Policies)
	}
	if list.Policies[0].ID != "cp-v2-1" || list.Policies[0].PlansCount != 2 {
		t.Fatalf("expected cp-v2-1 to have 2 plans linked, got %+v", list.Policies[0])
	}
	if list.Policies[1].ID != "cp-v2-2" || list.Policies[1].PlansCount != 0 {
		t.Fatalf("expected cp-v2-2 to have 0 plans linked, got %+v", list.Policies[1])
	}

	// Cross-tenant isolation
	respB := h.request("b", http.MethodGet, "/api/v2/brands/b/cancellation-policies", "", "", http.StatusOK)
	listB := decode[struct {
		Policies []struct {
			ID string `json:"id"`
		} `json:"policies"`
	}](t, respB)

	if len(listB.Policies) != 1 || listB.Policies[0].ID != "cp-v2-b" {
		t.Fatalf("unexpected tenant b policies: %+v", listB.Policies)
	}
}

func TestM4_PropertyRefundPolicies_Row162(t *testing.T) {
	h := startHotel(t, nil)

	h.seed(`INSERT INTO public.property_refund_policies (tenant, id, property_code, policy_code, is_default, updated_at)
		VALUES ('a', 'prp-1', 'PROP-01', 'FLEX', true, now()),
		       ('a', 'prp-2', 'PROP-01', 'STRICT', false, now()),
		       ('b', 'prp-b', 'PROP-02', 'NONREF', true, now())`)

	resp := h.request("a", http.MethodGet, "/api/v1/brands/a/properties/refund-policies", "", "", http.StatusOK)
	list := decode[struct {
		Policies []struct {
			ID           string `json:"id"`
			PropertyCode string `json:"propertyCode"`
			PolicyCode   string `json:"policyCode"`
			IsDefault    bool   `json:"isDefault"`
		} `json:"policies"`
		Truncated bool `json:"truncated"`
	}](t, resp)

	if len(list.Policies) != 2 {
		t.Fatalf("expected 2 refund policies for tenant a, got %d: %+v", len(list.Policies), list.Policies)
	}
	if list.Policies[0].PropertyCode != "PROP-01" || !list.Policies[0].IsDefault {
		t.Fatalf("unexpected policy 0: %+v", list.Policies[0])
	}

	// Cross-tenant isolation
	respB := h.request("b", http.MethodGet, "/api/v1/brands/b/properties/refund-policies", "", "", http.StatusOK)
	listB := decode[struct {
		Policies []struct {
			ID string `json:"id"`
		} `json:"policies"`
	}](t, respB)

	if len(listB.Policies) != 1 || listB.Policies[0].ID != "prp-b" {
		t.Fatalf("unexpected tenant b refund policies: %+v", listB.Policies)
	}
}

func TestM4_ResortLevyRevisions_Rows175And177(t *testing.T) {
	h := startHotel(t, nil)

	h.seed(`INSERT INTO public.resort_levies (tenant, id, name, rate_bps, active, updated_at)
		VALUES ('a', 'levy-test-1', 'City Tourism Tax', 500, true, now()),
		       ('b', 'levy-test-b', 'Tenant B Tax', 300, true, now())`)
	h.seed(`INSERT INTO public.resort_levy_revisions (tenant, id, levy_id, revision, rate_bps, effective_on)
		VALUES ('a', 'rlr-1', 'levy-test-1', 1, 400, '2026-01-01'),
		       ('a', 'rlr-2', 'levy-test-1', 2, 500, '2026-06-01'),
		       ('b', 'rlr-b', 'levy-test-b', 1, 300, '2026-01-01')`)

	// Row 175: v1
	resp175 := h.request("a", http.MethodGet, "/api/v1/brands/a/resort-levies/levy-test-1/revisions", "", "", http.StatusOK)
	revs175 := decode[struct {
		Revisions []struct {
			Revision    int32  `json:"revision"`
			RateBps     int32  `json:"rateBps"`
			EffectiveOn string `json:"effectiveOn"`
		} `json:"revisions"`
		Truncated bool `json:"truncated"`
	}](t, resp175)

	if len(revs175.Revisions) != 2 || revs175.Revisions[0].Revision != 1 || revs175.Revisions[1].RateBps != 500 {
		t.Fatalf("unexpected levy revisions v1: %+v", revs175)
	}

	// Row 177: v2
	resp177 := h.request("a", http.MethodGet, "/api/v2/brands/a/resort-levies/levy-test-1/revisions", "", "", http.StatusOK)
	revs177 := decode[struct {
		Revisions []struct {
			Revision int32 `json:"revision"`
		} `json:"revisions"`
	}](t, resp177)

	if len(revs177.Revisions) != 2 {
		t.Fatalf("unexpected levy revisions v2: %+v", revs177)
	}

	// 404 on nonexistent levy
	h.request("a", http.MethodGet, "/api/v1/brands/a/resort-levies/nonexistent/revisions", "", "", http.StatusNotFound)
	// 404 on cross-tenant
	h.request("b", http.MethodGet, "/api/v1/brands/b/resort-levies/levy-test-1/revisions", "", "", http.StatusNotFound)
}

func TestM4_UpgradePricesList_Row194(t *testing.T) {
	h := startHotel(t, nil)

	h.seed(`INSERT INTO public.upgrade_prices (tenant, id, name, currency, updated_at)
		VALUES ('a', 'up-test-1', 'Summer Upgrades', 'EUR', now()),
		       ('b', 'up-test-b', 'Tenant B Upgrades', 'USD', now())`)
	h.seed(`INSERT INTO public.upgrade_price_items (tenant, id, upgrade_price_id, room_class_code, stay_date, amount_cents)
		VALUES ('a', 'upi-1', 'up-test-1', 'DLX', '2026-07-01', 5000),
		       ('a', 'upi-2', 'up-test-1', 'STE', '2026-07-01', 12000),
		       ('b', 'upi-b', 'up-test-b', 'STD', '2026-07-01', 3000)`)

	resp := h.request("a", http.MethodGet, "/api/v1/brands/a/upgrade-prices", "", "", http.StatusOK)
	list := decode[struct {
		Prices []struct {
			ID       string `json:"id"`
			Name     string `json:"name"`
			Currency string `json:"currency"`
			Items    []struct {
				RoomClassCode string `json:"roomClassCode"`
				StayDate      string `json:"stayDate"`
				AmountCents   int64  `json:"amountCents"`
			} `json:"items"`
		} `json:"prices"`
		Truncated bool `json:"truncated"`
	}](t, resp)

	if len(list.Prices) != 1 || list.Prices[0].ID != "up-test-1" || len(list.Prices[0].Items) != 2 {
		t.Fatalf("unexpected upgrade prices: %+v", list)
	}
	if list.Prices[0].Items[0].RoomClassCode != "DLX" || list.Prices[0].Items[1].AmountCents != 12000 {
		t.Fatalf("unexpected items: %+v", list.Prices[0].Items)
	}

	// Cross-tenant isolation
	respB := h.request("b", http.MethodGet, "/api/v1/brands/b/upgrade-prices", "", "", http.StatusOK)
	listB := decode[struct {
		Prices []struct {
			ID string `json:"id"`
		} `json:"prices"`
	}](t, respB)

	if len(listB.Prices) != 1 || listB.Prices[0].ID != "up-test-b" {
		t.Fatalf("unexpected tenant b prices: %+v", listB)
	}
}

func TestM4_TrialRevisionsV3_Row227(t *testing.T) {
	h := startHotel(t, nil)

	h.seed(`INSERT INTO public.trials (tenant, id, name, status, updated_at)
		VALUES ('a', 'tr-test-1', 'Room Allocation Experiment', 'active', now()),
		       ('b', 'tr-test-b', 'Tenant B Experiment', 'draft', now())`)
	h.seed(`INSERT INTO public.trial_revisions (tenant, id, trial_id, revision, snapshot, created_at)
		VALUES ('a', 'trr-1', 'tr-test-1', 1, '{"weights":{"A":50,"B":50}}'::jsonb, now()),
		       ('a', 'trr-2', 'tr-test-1', 2, '{"weights":{"A":40,"B":60}}'::jsonb, now()),
		       ('b', 'trr-b', 'tr-test-b', 1, '{"weights":{"default":100}}'::jsonb, now())`)

	resp := h.request("a", http.MethodGet, "/api/v3/brands/a/trials/tr-test-1/revisions", "", "", http.StatusOK)
	list := decode[struct {
		Revisions []struct {
			ID       string          `json:"id"`
			TrialID  string          `json:"trialId"`
			Revision int32           `json:"revision"`
			Snapshot json.RawMessage `json:"snapshot"`
		} `json:"revisions"`
		Truncated bool `json:"truncated"`
	}](t, resp)

	if len(list.Revisions) != 2 || list.Revisions[0].Revision != 1 || list.Revisions[1].Revision != 2 {
		t.Fatalf("unexpected trial revisions: %+v", list)
	}
	if len(list.Revisions[0].Snapshot) == 0 {
		t.Fatalf("expected snapshot payload, got empty: %+v", list.Revisions[0])
	}

	// 404 on nonexistent trial
	h.request("a", http.MethodGet, "/api/v3/brands/a/trials/nonexistent/revisions", "", "", http.StatusNotFound)
	// 404 on cross-tenant
	h.request("b", http.MethodGet, "/api/v3/brands/b/trials/tr-test-1/revisions", "", "", http.StatusNotFound)
}

func TestM4_SharedSeasonsAndWindows_Row234(t *testing.T) {
	h := startHotel(t, nil)

	// Seasons and season_windows are shared tables with no tenant column
	h.seed(`INSERT INTO public.seasons (id, code, name, active, updated_at)
		VALUES ('sea-1', 'HIGH', 'High Season', true, now()),
		       ('sea-2', 'LOW', 'Low Season', false, now())`)
	h.seed(`INSERT INTO public.season_windows (id, season_id, starts_on, ends_on)
		VALUES ('sw-1', 'sea-1', '2026-06-01', '2026-08-31'),
		       ('sw-2', 'sea-1', '2026-12-15', '2027-01-05'),
		       ('sw-3', 'sea-2', '2026-02-01', '2026-03-31')`)

	// Brand A lists shared seasons
	respA := h.request("a", http.MethodGet, "/api/v1/brands/a/seasons", "", "", http.StatusOK)
	listA := decode[struct {
		Seasons []struct {
			ID      string `json:"id"`
			Code    string `json:"code"`
			Name    string `json:"name"`
			Active  bool   `json:"active"`
			Windows []struct {
				ID       string `json:"id"`
				StartsOn string `json:"startsOn"`
				EndsOn   string `json:"endsOn"`
			} `json:"windows"`
		} `json:"seasons"`
		Truncated bool `json:"truncated"`
	}](t, respA)

	if len(listA.Seasons) != 2 {
		t.Fatalf("expected 2 seasons, got %d: %+v", len(listA.Seasons), listA.Seasons)
	}
	highSeason := listA.Seasons[0]
	if highSeason.Code != "HIGH" || len(highSeason.Windows) != 2 {
		t.Fatalf("unexpected high season: %+v", highSeason)
	}
	if highSeason.Windows[0].StartsOn != "2026-06-01" || highSeason.Windows[0].EndsOn != "2026-08-31" {
		t.Fatalf("unexpected window 0: %+v", highSeason.Windows[0])
	}

	// Brand B also sees shared seasons
	respB := h.request("b", http.MethodGet, "/api/v1/brands/b/seasons", "", "", http.StatusOK)
	listB := decode[struct {
		Seasons []struct {
			ID string `json:"id"`
		} `json:"seasons"`
	}](t, respB)

	if len(listB.Seasons) != 2 {
		t.Fatalf("expected 2 shared seasons for brand b, got %d: %+v", len(listB.Seasons), listB.Seasons)
	}
}
