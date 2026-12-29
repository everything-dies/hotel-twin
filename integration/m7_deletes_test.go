package integration

import (
	"net/http"
	"testing"
)

func TestM7_Deletes_InUseRefusals(t *testing.T) {
	h := startHotel(t, nil)

	// 1. Row 64: Delete plan refuses when active
	h.seed(`INSERT INTO public.plans (tenant, id, name, status, rate_code_hash, updated_at)
		VALUES ('a', 'plan-act-1', 'Active Plan', 'active', 'hash-act', now()),
		       ('a', 'plan-dft-1', 'Draft Plan', 'draft', 'hash-dft', now())`)
	h.request("a", http.MethodDelete, "/api/v1/brands/a/plans/plan-act-1", "", "", http.StatusConflict)

	// Inactive plan deletes successfully
	h.request("a", http.MethodDelete, "/api/v1/brands/a/plans/plan-dft-1", "", "", http.StatusOK)
	h.check(`SELECT count(*) = 0 FROM public.plans WHERE tenant = 'a' AND id = 'plan-dft-1'`)

	// 2. Row 96: Child ages refuses when in use by extra child board waivers
	h.seed(`INSERT INTO public.child_ages (tenant, id, label, min_age, max_age, updated_at)
		VALUES ('a', 'ca-ref-1', 'Toddler', 2, 12, now())`)
	h.seed(`INSERT INTO public.extra_child_board_rules (tenant, id, name, fee_cents, active, updated_at)
		VALUES ('a', 'ecbr-ref-1', 'Extra Child Rule', 1500, true, now())`)
	h.seed(`INSERT INTO public.extra_child_board_waivers (tenant, id, rule_id, child_age_id, waived)
		VALUES ('a', 'ecbw-ref-1', 'ecbr-ref-1', 'ca-ref-1', true)`)

	h.request("a", http.MethodDelete, "/api/v1/brands/a/child-ages/ca-ref-1", "", "", http.StatusConflict)
	h.seed(`DELETE FROM public.extra_child_board_waivers WHERE tenant = 'a' AND id = 'ecbw-ref-1'`)
	h.request("a", http.MethodDelete, "/api/v1/brands/a/child-ages/ca-ref-1", "", "", http.StatusOK)
	h.check(`SELECT count(*) = 0 FROM public.child_ages WHERE tenant = 'a' AND id = 'ca-ref-1'`)

	// 3. Row 148: Weekend rule refuses when in use by plans
	h.seed(`INSERT INTO public.weekend_rules (tenant, id, name, active, updated_at)
		VALUES ('a', 'wr-ref-1', 'Weekend Rule', true, now())`)
	h.seed(`INSERT INTO public.plans (tenant, id, name, status, rate_code_hash, updated_at)
		VALUES ('a', 'p-wr-ref', 'WR Plan', 'draft', 'hash-wr', now())`)
	h.seed(`INSERT INTO public.plan_rule_links (tenant, id, plan_id, rule_kind, rule_id)
		VALUES ('a', 'prl-wr-1', 'p-wr-ref', 'weekend-rule', 'wr-ref-1')`)

	h.request("a", http.MethodDelete, "/api/v1/brands/a/weekend-rules/wr-ref-1", "", "", http.StatusConflict)
	h.seed(`DELETE FROM public.plan_rule_links WHERE tenant = 'a' AND id = 'prl-wr-1'`)
	h.request("a", http.MethodDelete, "/api/v1/brands/a/weekend-rules/wr-ref-1", "", "", http.StatusOK)
	h.check(`SELECT count(*) = 0 FROM public.weekend_rules WHERE tenant = 'a' AND id = 'wr-ref-1'`)

	// 4. Row 173: Resort levy refuses when in use by plans
	h.seed(`INSERT INTO public.resort_levies (tenant, id, name, rate_bps, active, updated_at)
		VALUES ('a', 'rl-ref-1', 'Resort Levy', 500, true, now())`)
	h.seed(`INSERT INTO public.plan_rule_links (tenant, id, plan_id, rule_kind, rule_id)
		VALUES ('a', 'prl-rl-1', 'p-wr-ref', 'resort-levy', 'rl-ref-1')`)

	h.request("a", http.MethodDelete, "/api/v1/brands/a/resort-levies/rl-ref-1", "", "", http.StatusConflict)
	h.seed(`DELETE FROM public.plan_rule_links WHERE tenant = 'a' AND id = 'prl-rl-1'`)
	h.request("a", http.MethodDelete, "/api/v1/brands/a/resort-levies/rl-ref-1", "", "", http.StatusOK)
	h.check(`SELECT count(*) = 0 FROM public.resort_levies WHERE tenant = 'a' AND id = 'rl-ref-1'`)

	// 5. Row 189: Early booking rule refuses when in use by plans
	h.seed(`INSERT INTO public.early_booking_rules (tenant, id, name, lead_days, discount_bps, active, updated_at)
		VALUES ('a', 'ebr-ref-1', 'EB Rule', 30, 1000, true, now())`)
	h.seed(`INSERT INTO public.plan_rule_links (tenant, id, plan_id, rule_kind, rule_id)
		VALUES ('a', 'prl-ebr-1', 'p-wr-ref', 'early-booking-rule', 'ebr-ref-1')`)

	h.request("a", http.MethodDelete, "/api/v1/brands/a/early-booking-rules/ebr-ref-1", "", "", http.StatusConflict)
	h.seed(`DELETE FROM public.plan_rule_links WHERE tenant = 'a' AND id = 'prl-ebr-1'`)
	h.request("a", http.MethodDelete, "/api/v1/brands/a/early-booking-rules/ebr-ref-1", "", "", http.StatusOK)
	h.check(`SELECT count(*) = 0 FROM public.early_booking_rules WHERE tenant = 'a' AND id = 'ebr-ref-1'`)

	// 6. Row 57: Stay length band exception refuses when in use by plans
	h.seed(`INSERT INTO public.stay_length_bands (tenant, id, label, min_nights, max_nights, active, updated_at)
		VALUES ('a', 'slb-1', 'Short Stay', 1, 3, true, now())`)
	h.seed(`INSERT INTO public.stay_length_band_exceptions (tenant, id, band_id, code, reason, updated_at)
		VALUES ('a', 'slbe-ref-1', 'slb-1', 'EX1', 'holiday', now())`)
	h.seed(`INSERT INTO public.plan_rule_links (tenant, id, plan_id, rule_kind, rule_id)
		VALUES ('a', 'prl-slbe-1', 'p-wr-ref', 'stay-length-band-exception', 'slbe-ref-1')`)

	h.request("a", http.MethodDelete, "/api/v1/brands/a/stay-length/bands/exceptions/slbe-ref-1", "", "", http.StatusConflict)
	h.seed(`DELETE FROM public.plan_rule_links WHERE tenant = 'a' AND id = 'prl-slbe-1'`)
	h.request("a", http.MethodDelete, "/api/v1/brands/a/stay-length/bands/exceptions/slbe-ref-1", "", "", http.StatusOK)
	h.check(`SELECT count(*) = 0 FROM public.stay_length_band_exceptions WHERE tenant = 'a' AND id = 'slbe-ref-1'`)
}

func TestM7_Deletes_HardDeletesAndGuardedPlanProtection(t *testing.T) {
	h := startHotel(t, nil)

	// 1. Row 114: Late checkout rule with child tiers and plan link, protected by guarded plan
	h.seed(`INSERT INTO public.late_check_out_rules (tenant, id, name, active, updated_at)
		VALUES ('a', 'lco-test-1', 'Late Checkout Rule', true, now())`)
	h.seed(`INSERT INTO public.late_check_out_rule_tiers (tenant, id, rule_id, checkout_hour, fee_cents)
		VALUES ('a', 'lcot-test-1', 'lco-test-1', 14, 2000),
		       ('a', 'lcot-test-2', 'lco-test-1', 16, 4000)`)
	h.seed(`INSERT INTO public.plans (tenant, id, name, status, rate_code_hash, updated_at)
		VALUES ('a', 'p-lco-gd', 'Guarded Plan', 'active', 'hash-gd', now())`)
	h.seed(`INSERT INTO public.plan_rule_links (tenant, id, plan_id, rule_kind, rule_id)
		VALUES ('a', 'prl-lco-1', 'p-lco-gd', 'late-check-out-rule', 'lco-test-1')`)

	// Create open flow run and guard the plan
	h.seed(`INSERT INTO public.flow_runs (tenant, id, feature, region, request_key, principal, trace_id, state, state_version, state_data, expires_at)
		VALUES ('a', 'run-guard-test', 'meal-packages', 'eu-central', 'rk1', 'alice', 'tr1', 'pending', 1, '{}'::jsonb, now() + interval '1 day')`)
	h.seed(`INSERT INTO public.flow_guards (tenant, row_table, row_id, run_id)
		VALUES ('a', 'plans', 'p-lco-gd', 'run-guard-test')`)

	// Deleting the rule must be blocked with 409 because a linked plan is guarded
	h.request("a", http.MethodDelete, "/api/v1/brands/a/late-check-out-rules/lco-test-1", "", "", http.StatusConflict)

	// Remove guard: delete should succeed, clean links, and cascade child tiers
	h.seed(`DELETE FROM public.flow_guards WHERE tenant = 'a' AND run_id = 'run-guard-test'`)
	h.request("a", http.MethodDelete, "/api/v1/brands/a/late-check-out-rules/lco-test-1", "", "", http.StatusOK)
	h.check(`SELECT count(*) = 0 FROM public.late_check_out_rules WHERE tenant = 'a' AND id = 'lco-test-1'`)
	h.check(`SELECT count(*) = 0 FROM public.late_check_out_rule_tiers WHERE tenant = 'a' AND rule_id = 'lco-test-1'`)
	h.check(`SELECT count(*) = 0 FROM public.plan_rule_links WHERE tenant = 'a' AND rule_id = 'lco-test-1'`)

	// 2. Row 102: Loyalty exclusions with deferred cyclic FK and plan link
	h.seed(`INSERT INTO public.loyalty_exclusions (tenant, id, name, current_version_id, updated_at)
		VALUES ('a', 'le-test-1', 'Loyalty Excl', NULL, now())`)
	h.seed(`INSERT INTO public.loyalty_exclusion_versions (tenant, id, exclusion_id, revision, payload, created_at)
		VALUES ('a', 'lev-test-1', 'le-test-1', 1, '{"tiers":["SILVER"]}'::jsonb, now())`)
	h.seed(`UPDATE public.loyalty_exclusions SET current_version_id = 'lev-test-1' WHERE id = 'le-test-1'`)
	h.seed(`INSERT INTO public.plan_rate_codes (tenant, id, plan_id, code, currency, base_cents, updated_at)
		VALUES ('a', 'prc-le-1', 'p-lco-gd', 'STD', 'EUR', 10000, now())`)
	h.seed(`INSERT INTO public.plan_loyalty_exclusions (tenant, id, plan_id, rate_code_id, exclusion_id)
		VALUES ('a', 'ple-test-1', 'p-lco-gd', 'prc-le-1', 'le-test-1')`)

	h.request("a", http.MethodDelete, "/api/v1/brands/a/loyalty-exclusions/le-test-1", "", "", http.StatusOK)
	h.check(`SELECT count(*) = 0 FROM public.loyalty_exclusions WHERE tenant = 'a' AND id = 'le-test-1'`)
	h.check(`SELECT count(*) = 0 FROM public.loyalty_exclusion_versions WHERE tenant = 'a' AND exclusion_id = 'le-test-1'`)
	h.check(`SELECT count(*) = 0 FROM public.plan_loyalty_exclusions WHERE tenant = 'a' AND exclusion_id = 'le-test-1'`)

	// 3. Row 108: Room class exclusions with deferred cyclic FK and plan link
	h.seed(`INSERT INTO public.room_class_exclusions (tenant, id, name, current_version_id, updated_at)
		VALUES ('a', 'rce-test-1', 'Room Class Excl', NULL, now())`)
	h.seed(`INSERT INTO public.room_class_exclusion_versions (tenant, id, exclusion_id, revision, payload, created_at)
		VALUES ('a', 'rcev-test-1', 'rce-test-1', 1, '{"classes":["DLX"]}'::jsonb, now())`)
	h.seed(`UPDATE public.room_class_exclusions SET current_version_id = 'rcev-test-1' WHERE id = 'rce-test-1'`)
	h.seed(`INSERT INTO public.plan_room_class_exclusions (tenant, id, plan_id, rate_code_id, exclusion_id)
		VALUES ('a', 'prce-test-1', 'p-lco-gd', 'prc-le-1', 'rce-test-1')`)

	h.request("a", http.MethodDelete, "/api/v1/brands/a/room-class-exclusions/rce-test-1", "", "", http.StatusOK)
	h.check(`SELECT count(*) = 0 FROM public.room_class_exclusions WHERE tenant = 'a' AND id = 'rce-test-1'`)
	h.check(`SELECT count(*) = 0 FROM public.room_class_exclusion_versions WHERE tenant = 'a' AND exclusion_id = 'rce-test-1'`)
	h.check(`SELECT count(*) = 0 FROM public.plan_room_class_exclusions WHERE tenant = 'a' AND exclusion_id = 'rce-test-1'`)

	// 4. Rows 75 & 76: Individual plan rate code exclusions
	h.seed(`INSERT INTO public.room_class_exclusions (tenant, id, name, current_version_id, updated_at)
		VALUES ('a', 'rce-ind-1', 'Room Class Excl Ind', NULL, now())`)
	h.seed(`INSERT INTO public.loyalty_exclusions (tenant, id, name, current_version_id, updated_at)
		VALUES ('a', 'le-ind-1', 'Loyalty Excl Ind', NULL, now())`)
	h.seed(`INSERT INTO public.plan_room_class_exclusions (tenant, id, plan_id, rate_code_id, exclusion_id)
		VALUES ('a', 'prce-ind-1', 'p-lco-gd', 'prc-le-1', 'rce-ind-1')`)
	h.seed(`INSERT INTO public.plan_loyalty_exclusions (tenant, id, plan_id, rate_code_id, exclusion_id)
		VALUES ('a', 'ple-ind-1', 'p-lco-gd', 'prc-le-1', 'le-ind-1')`)

	// Row 75
	h.request("a", http.MethodDelete, "/api/v3/brands/a/plans/p-lco-gd/rate-codes/STD/room-class-exclusions/rce-ind-1", "", "", http.StatusOK)
	h.check(`SELECT count(*) = 0 FROM public.plan_room_class_exclusions WHERE tenant = 'a' AND id = 'prce-ind-1'`)

	// Row 76
	h.request("a", http.MethodDelete, "/api/v3/brands/a/plans/p-lco-gd/rate-codes/STD/loyalty-exclusions/le-ind-1", "", "", http.StatusOK)
	h.check(`SELECT count(*) = 0 FROM public.plan_loyalty_exclusions WHERE tenant = 'a' AND id = 'ple-ind-1'`)

	// 5. Row 119: Member discount rule
	h.seed(`INSERT INTO public.member_discount_rules (tenant, id, name, discount_bps, active, updated_at)
		VALUES ('a', 'mdr-test-1', 'Member Rule', 1000, true, now())`)
	h.seed(`INSERT INTO public.member_discount_waivers (tenant, id, rule_id, tier_code, waiver_bps)
		VALUES ('a', 'mdw-test-1', 'mdr-test-1', 'GOLD', 200)`)
	h.seed(`INSERT INTO public.plan_rule_links (tenant, id, plan_id, rule_kind, rule_id)
		VALUES ('a', 'prl-mdr-1', 'p-lco-gd', 'member-discount-rule', 'mdr-test-1')`)

	h.request("a", http.MethodDelete, "/api/v1/brands/a/member-discount-rules/mdr-test-1", "", "", http.StatusOK)
	h.check(`SELECT count(*) = 0 FROM public.member_discount_rules WHERE tenant = 'a' AND id = 'mdr-test-1'`)
	h.check(`SELECT count(*) = 0 FROM public.member_discount_waivers WHERE tenant = 'a' AND rule_id = 'mdr-test-1'`)
	h.check(`SELECT count(*) = 0 FROM public.plan_rule_links WHERE tenant = 'a' AND rule_id = 'mdr-test-1'`)

	// 6. Row 131: Nonrefundable rule
	h.seed(`INSERT INTO public.nonrefundable_rules (tenant, id, name, discount_bps, active, updated_at)
		VALUES ('a', 'nr-test-1', 'Nonref Rule', 1200, true, now())`)
	h.seed(`INSERT INTO public.nonrefundable_waivers (tenant, id, rule_id, channel_code, note)
		VALUES ('a', 'nrw-test-1', 'nr-test-1', 'DIR', 'test')`)
	h.seed(`INSERT INTO public.plan_rule_links (tenant, id, plan_id, rule_kind, rule_id)
		VALUES ('a', 'prl-nr-1', 'p-lco-gd', 'nonrefundable-rule', 'nr-test-1')`)

	h.request("a", http.MethodDelete, "/api/v1/brands/a/nonrefundable-rules/nr-test-1", "", "", http.StatusOK)
	h.check(`SELECT count(*) = 0 FROM public.nonrefundable_rules WHERE tenant = 'a' AND id = 'nr-test-1'`)
	h.check(`SELECT count(*) = 0 FROM public.nonrefundable_waivers WHERE tenant = 'a' AND rule_id = 'nr-test-1'`)
	h.check(`SELECT count(*) = 0 FROM public.plan_rule_links WHERE tenant = 'a' AND rule_id = 'nr-test-1'`)

	// 7. Row 137: Extra child board rule
	h.seed(`INSERT INTO public.child_ages (tenant, id, label, min_age, max_age, updated_at)
		VALUES ('a', 'ca-test-ec', 'Older Child', 3, 10, now())`)
	h.seed(`INSERT INTO public.extra_child_board_rules (tenant, id, name, fee_cents, active, updated_at)
		VALUES ('a', 'ecb-test-1', 'Child Board Rule', 1500, true, now())`)
	h.seed(`INSERT INTO public.extra_child_board_waivers (tenant, id, rule_id, child_age_id, waived)
		VALUES ('a', 'ecbw-test-1', 'ecb-test-1', 'ca-test-ec', true)`)
	h.seed(`INSERT INTO public.plan_rule_links (tenant, id, plan_id, rule_kind, rule_id)
		VALUES ('a', 'prl-ecb-1', 'p-lco-gd', 'extra-child-board-rule', 'ecb-test-1')`)

	h.request("a", http.MethodDelete, "/api/v1/brands/a/extra-child-board-rules/ecb-test-1", "", "", http.StatusOK)
	h.check(`SELECT count(*) = 0 FROM public.extra_child_board_rules WHERE tenant = 'a' AND id = 'ecb-test-1'`)
	h.check(`SELECT count(*) = 0 FROM public.extra_child_board_waivers WHERE tenant = 'a' AND rule_id = 'ecb-test-1'`)
	h.check(`SELECT count(*) = 0 FROM public.plan_rule_links WHERE tenant = 'a' AND rule_id = 'ecb-test-1'`)

	// 8. Row 155: Pet boarding board rule
	h.seed(`INSERT INTO public.pet_types (tenant, id, code, name, updated_at)
		VALUES ('a', 'pt-dog', 'DOG', 'Dog', now())`)
	h.seed(`INSERT INTO public.pet_boarding_board_rules (tenant, id, name, active, updated_at)
		VALUES ('a', 'pbbr-test-1', 'Pet Boarding Rule', true, now())`)
	h.seed(`INSERT INTO public.pet_boarding_board_tiers (tenant, id, rule_id, pet_type_id, fee_cents)
		VALUES ('a', 'pbbt-test-1', 'pbbr-test-1', 'pt-dog', 3000)`)
	h.seed(`INSERT INTO public.plan_rule_links (tenant, id, plan_id, rule_kind, rule_id)
		VALUES ('a', 'prl-pbbr-1', 'p-lco-gd', 'pet-boarding-board-rule', 'pbbr-test-1')`)

	h.request("a", http.MethodDelete, "/api/v1/brands/a/pet-boarding-board-rules/pbbr-test-1", "", "", http.StatusOK)
	h.check(`SELECT count(*) = 0 FROM public.pet_boarding_board_rules WHERE tenant = 'a' AND id = 'pbbr-test-1'`)
	h.check(`SELECT count(*) = 0 FROM public.pet_boarding_board_tiers WHERE tenant = 'a' AND rule_id = 'pbbr-test-1'`)
	h.check(`SELECT count(*) = 0 FROM public.plan_rule_links WHERE tenant = 'a' AND rule_id = 'pbbr-test-1'`)
}

func TestM7_Deletes_SoftDeletesAndLinkCleanup(t *testing.T) {
	h := startHotel(t, nil)

	h.seed(`INSERT INTO public.plans (tenant, id, name, status, rate_code_hash, updated_at)
		VALUES ('a', 'p-soft-1', 'Soft Plan', 'draft', 'hash-soft', now())`)

	// 1. Row 143: Cleaning board rule
	h.seed(`INSERT INTO public.cleaning_board_rules (tenant, id, name, fee_cents, active, updated_at)
		VALUES ('a', 'cbr-test-1', 'Cleaning Rule', 2500, true, now())`)
	h.seed(`INSERT INTO public.plan_rule_links (tenant, id, plan_id, rule_kind, rule_id)
		VALUES ('a', 'prl-cbr-1', 'p-soft-1', 'cleaning-board-rule', 'cbr-test-1')`)

	h.request("a", http.MethodDelete, "/api/v1/brands/a/cleaning-board-rules/cbr-test-1", "", "", http.StatusOK)
	h.check(`SELECT NOT active FROM public.cleaning_board_rules WHERE tenant = 'a' AND id = 'cbr-test-1'`)
	h.check(`SELECT count(*) = 0 FROM public.plan_rule_links WHERE tenant = 'a' AND rule_id = 'cbr-test-1'`)
	// Second delete returns 404 because active is false
	h.request("a", http.MethodDelete, "/api/v1/brands/a/cleaning-board-rules/cbr-test-1", "", "", http.StatusNotFound)

	// 2. Row 160: Breakfast board rule
	h.seed(`INSERT INTO public.breakfast_board_rules (tenant, id, name, fee_cents, active, updated_at)
		VALUES ('a', 'bbr-test-1', 'Breakfast Rule', 1200, true, now())`)
	h.seed(`INSERT INTO public.plan_rule_links (tenant, id, plan_id, rule_kind, rule_id)
		VALUES ('a', 'prl-bbr-1', 'p-soft-1', 'breakfast-board-rule', 'bbr-test-1')`)

	h.request("a", http.MethodDelete, "/api/v1/brands/a/breakfast-board-rules/bbr-test-1", "", "", http.StatusOK)
	h.check(`SELECT NOT active FROM public.breakfast_board_rules WHERE tenant = 'a' AND id = 'bbr-test-1'`)
	h.check(`SELECT count(*) = 0 FROM public.plan_rule_links WHERE tenant = 'a' AND rule_id = 'bbr-test-1'`)
	h.request("a", http.MethodDelete, "/api/v1/brands/a/breakfast-board-rules/bbr-test-1", "", "", http.StatusNotFound)

	// 3. Row 168: Service board rule
	h.seed(`INSERT INTO public.service_board_rules (tenant, id, name, fee_cents, active, updated_at)
		VALUES ('a', 'sbr-test-1', 'Service Rule', 800, true, now())`)
	h.seed(`INSERT INTO public.plan_rule_links (tenant, id, plan_id, rule_kind, rule_id)
		VALUES ('a', 'prl-sbr-1', 'p-soft-1', 'service-board-rule', 'sbr-test-1')`)

	h.request("a", http.MethodDelete, "/api/v1/brands/a/service-board-rules/sbr-test-1", "", "", http.StatusOK)
	h.check(`SELECT NOT active FROM public.service_board_rules WHERE tenant = 'a' AND id = 'sbr-test-1'`)
	h.check(`SELECT count(*) = 0 FROM public.plan_rule_links WHERE tenant = 'a' AND rule_id = 'sbr-test-1'`)
	h.request("a", http.MethodDelete, "/api/v1/brands/a/service-board-rules/sbr-test-1", "", "", http.StatusNotFound)

	// 4. Row 182: Linen board rule
	h.seed(`INSERT INTO public.linen_board_rules (tenant, id, name, fee_cents, active, updated_at)
		VALUES ('a', 'lbr-test-1', 'Linen Rule', 500, true, now())`)
	h.seed(`INSERT INTO public.plan_rule_links (tenant, id, plan_id, rule_kind, rule_id)
		VALUES ('a', 'prl-lbr-1', 'p-soft-1', 'linen-board-rule', 'lbr-test-1')`)

	h.request("a", http.MethodDelete, "/api/v1/brands/a/linen-board-rules/lbr-test-1", "", "", http.StatusOK)
	h.check(`SELECT NOT active FROM public.linen_board_rules WHERE tenant = 'a' AND id = 'lbr-test-1'`)
	h.check(`SELECT count(*) = 0 FROM public.plan_rule_links WHERE tenant = 'a' AND rule_id = 'lbr-test-1'`)
	h.request("a", http.MethodDelete, "/api/v1/brands/a/linen-board-rules/lbr-test-1", "", "", http.StatusNotFound)
}

func TestM7_Deletes_ChildrenLinksAndEnrollment(t *testing.T) {
	h := startHotel(t, nil)

	// 1. Row 85: Undo meal-package enrollment
	h.seed(`INSERT INTO public.plans (tenant, id, name, status, rate_code_hash, updated_at)
		VALUES ('a', 'p-mpr-enroll', 'Enroll Plan', 'active', 'hash-enroll', now())`)
	h.seed(`INSERT INTO public.meal_package_runs (tenant, id, plan_id, status, enrolled, result_payload, updated_at)
		VALUES ('a', 'mpr-enrolled-1', 'p-mpr-enroll', 'completed', true, '{"amountCents":2000}'::jsonb, now())`)

	// If another flow is open (guarded plan), refused with 409
	h.seed(`INSERT INTO public.flow_runs (tenant, id, feature, region, request_key, principal, trace_id, state, state_version, state_data, expires_at)
		VALUES ('a', 'run-open-mpr', 'meal-packages', 'eu-central', 'rk-mpr', 'alice', 'tr-mpr', 'pending', 1, '{}'::jsonb, now() + interval '1 day')`)
	h.seed(`INSERT INTO public.flow_guards (tenant, row_table, row_id, run_id)
		VALUES ('a', 'plans', 'p-mpr-enroll', 'run-open-mpr')`)
	h.request("a", http.MethodDelete, "/api/v3/brands/a/plans/p-mpr-enroll/meal-packages/mpr-enrolled-1/enrollment", "", "", http.StatusConflict)

	h.seed(`DELETE FROM public.flow_guards WHERE tenant = 'a' AND run_id = 'run-open-mpr'`)
	h.request("a", http.MethodDelete, "/api/v3/brands/a/plans/p-mpr-enroll/meal-packages/mpr-enrolled-1/enrollment", "", "", http.StatusOK)
	h.check(`SELECT NOT enrolled FROM public.meal_package_runs WHERE tenant = 'a' AND id = 'mpr-enrolled-1'`)

	// 2. Child waivers: Rows 120, 132, 138, 190
	// Row 120
	h.seed(`INSERT INTO public.member_discount_rules (tenant, id, name, discount_bps, active, updated_at)
		VALUES ('a', 'mdr-waiver-1', 'MDR Waiver', 1000, true, now())`)
	h.seed(`INSERT INTO public.member_discount_waivers (tenant, id, rule_id, tier_code, waiver_bps)
		VALUES ('a', 'mdw-del-1', 'mdr-waiver-1', 'PLAT', 300)`)
	h.request("a", http.MethodDelete, "/api/v1/brands/a/member-discount-rules/waivers/mdw-del-1", "", "", http.StatusOK)
	h.check(`SELECT count(*) = 0 FROM public.member_discount_waivers WHERE tenant = 'a' AND id = 'mdw-del-1'`)

	// Row 132
	h.seed(`INSERT INTO public.nonrefundable_rules (tenant, id, name, discount_bps, active, updated_at)
		VALUES ('a', 'nr-waiver-1', 'NR Waiver', 1000, true, now())`)
	h.seed(`INSERT INTO public.nonrefundable_waivers (tenant, id, rule_id, channel_code, note)
		VALUES ('a', 'nrw-del-1', 'nr-waiver-1', 'OTA', 'promo')`)
	h.request("a", http.MethodDelete, "/api/v1/brands/a/nonrefundable-rules/waivers/nrw-del-1", "", "", http.StatusOK)
	h.check(`SELECT count(*) = 0 FROM public.nonrefundable_waivers WHERE tenant = 'a' AND id = 'nrw-del-1'`)

	// Row 138
	h.seed(`INSERT INTO public.child_ages (tenant, id, label, min_age, max_age, updated_at)
		VALUES ('a', 'ca-waiver-1', 'Young Child', 4, 8, now())`)
	h.seed(`INSERT INTO public.extra_child_board_rules (tenant, id, name, fee_cents, active, updated_at)
		VALUES ('a', 'ecb-waiver-1', 'ECB Waiver', 1000, true, now())`)
	h.seed(`INSERT INTO public.extra_child_board_waivers (tenant, id, rule_id, child_age_id, waived)
		VALUES ('a', 'ecbw-del-1', 'ecb-waiver-1', 'ca-waiver-1', true)`)
	h.request("a", http.MethodDelete, "/api/v1/brands/a/extra-child-board-rules/waivers/ecbw-del-1", "", "", http.StatusOK)
	h.check(`SELECT count(*) = 0 FROM public.extra_child_board_waivers WHERE tenant = 'a' AND id = 'ecbw-del-1'`)

	// Row 190
	h.seed(`INSERT INTO public.early_booking_rules (tenant, id, name, lead_days, discount_bps, active, updated_at)
		VALUES ('a', 'ebr-waiver-1', 'EBR Waiver', 20, 500, true, now())`)
	h.seed(`INSERT INTO public.early_booking_waivers (tenant, id, rule_id, room_class_code, waiver_bps)
		VALUES ('a', 'ebw-del-1', 'ebr-waiver-1', 'SUITE', 100)`)
	h.request("a", http.MethodDelete, "/api/v1/brands/a/early-booking-rules/waivers/ebw-del-1", "", "", http.StatusOK)
	h.check(`SELECT count(*) = 0 FROM public.early_booking_waivers WHERE tenant = 'a' AND id = 'ebw-del-1'`)

	// 3. Row 198: Upgrade prices with child items
	h.seed(`INSERT INTO public.upgrade_prices (tenant, id, name, currency, updated_at)
		VALUES ('a', 'up-del-1', 'UP Item', 'EUR', now())`)
	h.seed(`INSERT INTO public.upgrade_price_items (tenant, id, upgrade_price_id, room_class_code, stay_date, amount_cents)
		VALUES ('a', 'upi-del-1', 'up-del-1', 'STD', '2027-01-01', 5000)`)
	h.request("a", http.MethodDelete, "/api/v1/brands/a/upgrade-prices/up-del-1", "", "", http.StatusOK)
	h.check(`SELECT count(*) = 0 FROM public.upgrade_prices WHERE tenant = 'a' AND id = 'up-del-1'`)
	h.check(`SELECT count(*) = 0 FROM public.upgrade_price_items WHERE tenant = 'a' AND upgrade_price_id = 'up-del-1'`)

	// 4. Rows 3 & 5: Room class upgrade exclusions
	h.seed(`INSERT INTO public.room_class_upgrades (tenant, id, name, position, active, payload, updated_at)
		VALUES ('a', 'rcu-test-1', 'Upgrade 1', 1, true, '{}'::jsonb, now())`)
	h.seed(`INSERT INTO public.room_class_upgrade_ranks (tenant, id, upgrade_id, rank_order, room_class_code, updated_at)
		VALUES ('a', 'rank-test-1', 'rcu-test-1', 1, 'STD', now())`)
	h.seed(`INSERT INTO public.room_class_exclusions (tenant, id, name, current_version_id, updated_at)
		VALUES ('a', 'rce-rcu-1', 'RCE RCU', NULL, now())`)
	h.seed(`INSERT INTO public.loyalty_exclusions (tenant, id, name, current_version_id, updated_at)
		VALUES ('a', 'le-rcu-1', 'LE RCU', NULL, now())`)
	h.seed(`INSERT INTO public.room_class_upgrade_room_exclusions (tenant, id, upgrade_id, exclusion_id, updated_at)
		VALUES ('a', 'rcure-1', 'rcu-test-1', 'rce-rcu-1', now())`)
	h.seed(`INSERT INTO public.room_class_upgrade_loyalty_exclusions (tenant, id, upgrade_id, rank_id, exclusion_id, updated_at)
		VALUES ('a', 'rcule-1', 'rcu-test-1', 'rank-test-1', 'le-rcu-1', now())`)

	// Row 3
	h.request("a", http.MethodDelete, "/api/v2/brands/a/room-class-upgrades/rcu-test-1/room-class-exclusions/rce-rcu-1", "", "", http.StatusOK)
	h.check(`SELECT count(*) = 0 FROM public.room_class_upgrade_room_exclusions WHERE tenant = 'a' AND id = 'rcure-1'`)

	// Row 5
	h.request("a", http.MethodDelete, "/api/v2/brands/a/room-class-upgrades/rcu-test-1/ranks/rank-test-1/loyalty-exclusions/le-rcu-1", "", "", http.StatusOK)
	h.check(`SELECT count(*) = 0 FROM public.room_class_upgrade_loyalty_exclusions WHERE tenant = 'a' AND id = 'rcule-1'`)

	// Cross-tenant 404
	h.request("b", http.MethodDelete, "/api/v1/brands/b/upgrade-prices/up-del-1", "", "", http.StatusNotFound)

	// Audit records published
	h.check(`SELECT count(*) > 0 FROM public.outbox_messages WHERE topic = 'audit' AND tenant = 'a'`)
}
