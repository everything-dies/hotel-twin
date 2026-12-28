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
            AND c.relname IN ('markets','resort_amenities','seasons','season_windows',
                              'plans','plan_rule_links','cancellation_policies',
                              'room_class_upgrades','room_class_upgrade_ranks','plan_rate_codes','meal_package_runs',
                              'early_booking_feed_snapshots','early_booking_latest_snapshots',
                              'trials','trial_room_pools','control_plan_pledges',
                              'upgrade_prices','upgrade_price_items','channel_weights',
                              'allotments','allotment_orders','trial_revisions','test_arm_bindings',
                              'room_upgrade_options','voucher_terms','stay_length_samples',
                              'allotment_runs','group_booking_blocks')`).Scan(&tables, &foreignKeys, &secured)
		if queryErr != nil || tables != want || (want > 0 && (foreignKeys != 24 || secured != 24)) {
			t.Fatalf("hotel tables %d, tenant references %d, forced RLS %d: %v", tables, foreignKeys, secured, queryErr)
		}
	}
	check(28)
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
