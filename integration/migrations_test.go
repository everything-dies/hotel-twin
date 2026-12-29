package integration

import (
	"context"
	"strings"
	"testing"

	"example.com/hotel-twin/store/migrations"
	"github.com/everything-dies/mechanization-takes-command/platform/storetest"
)

func TestCatalogMigrations(t *testing.T) {
	ctx := t.Context()
	pool := storetest.New(t)
	admin := storetest.Admin(t, pool)
	tx, err := admin.Begin(ctx)
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = tx.Rollback(context.WithoutCancel(ctx)) }()

	check := func(want int) {
		t.Helper()
		var tables, foreignKeys, secured int
		queryErr := tx.QueryRow(ctx, `SELECT count(DISTINCT c.oid), count(f.oid),
            count(*) FILTER (WHERE c.relrowsecurity AND c.relforcerowsecurity)
            FROM pg_class c LEFT JOIN pg_constraint f
            ON f.conrelid=c.oid AND f.confrelid='public.tenants'::regclass
            WHERE c.relnamespace='public'::regnamespace
            AND c.relname IN ('markets',
                              'resort_amenities',
                              'seasons',
                              'season_windows',
                              'cancellation_policies',
                              'plans',
                              'plan_rule_links',
                              'room_class_upgrades',
                              'room_class_upgrade_ranks',
                              'plan_rate_codes',
                              'meal_package_runs',
                              'early_booking_feed_snapshots',
                              'early_booking_latest_snapshots',
                              'trials',
                              'trial_room_pools',
                              'control_plan_pledges',
                              'upgrade_prices',
                              'upgrade_price_items',
                              'channel_weights',
                              'allotments',
                              'allotment_orders',
                              'trial_revisions',
                              'test_arm_bindings',
                              'room_upgrade_options',
                              'voucher_terms',
                              'stay_length_samples',
                              'allotment_runs',
                              'group_booking_blocks',
                              'room_class_exclusions',
                              'room_class_exclusion_versions',
                              'room_class_upgrade_room_exclusions',
                              'loyalty_exclusions',
                              'loyalty_exclusion_versions',
                              'room_class_upgrade_loyalty_exclusions',
                              'plan_room_class_exclusions',
                              'plan_loyalty_exclusions',
                              'control_rules',
                              'member_discount_rules',
                              'member_discount_waivers',
                              'nonrefundable_rules',
                              'nonrefundable_waivers',
                              'early_booking_rules',
                              'early_booking_waivers',
                              'late_check_out_rules',
                              'late_check_out_rule_tiers',
                              'weekend_rules',
                              'weekend_rule_tiers',
                              'property_refund_policies',
                              'child_ages',
                              'extra_child_board_rules',
                              'extra_child_board_waivers',
                              'cleaning_board_rules',
                              'pet_types',
                              'pet_boarding_board_rules',
                              'pet_boarding_board_tiers',
                              'breakfast_board_rules',
                              'service_board_rules',
                              'resort_levies',
                              'resort_levy_revisions',
                              'linen_board_rules',
                              'forecasts',
                              'forecast_periods',
                              'yield_projections',
                              'yield_projection_windows',
                              'yield_projection_tiers',
                              'yield_projection_targets',
                              'seven_day_estimates',
                              'upgrade_queue_assignments',
                              'upgrade_queue_assignment_parts',
                              'trial_variants',
                              'test_arm_binding_copies',
                              'room_pool_members',
                              'sample_inventories',
                              'guest_segments',
                              'guest_segment_criteria',
                              'eligible_loyalty_guests',
                              'stay_rehearsals',
                              'stay_length_bands',
                              'stay_length_band_exceptions',
                              'plan_change_requests',
                              'draft_revisions',
                              'sandbox_rooms')`).Scan(&tables, &foreignKeys, &secured)
		if queryErr != nil || tables != want || (want > 0 && (foreignKeys != 78 || secured != 78)) {
			t.Fatalf("hotel tables %d, tenant references %d, forced RLS %d: %v", tables, foreignKeys, secured, queryErr)
		}
	}
	check(82)
	files, err := migrations.Files.ReadDir(".")
	if err != nil {
		t.Fatal(err)
	}
	for i := len(files) - 1; i >= 0; i-- {
		name := files[i].Name()
		sql, err := migrations.Files.ReadFile(name)
		if err != nil {
			t.Fatal(err)
		}
		_, down, ok := strings.Cut(string(sql), "-- +goose Down")
		if !ok {
			t.Fatalf("%s has no down migration", name)
		}
		if _, err := tx.Exec(ctx, down); err != nil {
			t.Fatalf("%s: %v", name, err)
		}
	}
	check(0)
}
