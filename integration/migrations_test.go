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
	defer tx.Rollback(context.WithoutCancel(ctx))

	check := func(want int) {
		t.Helper()
		var tables, foreignKeys int
		err := tx.QueryRow(ctx, `SELECT count(DISTINCT c.oid), count(f.oid)
            FROM pg_class c LEFT JOIN pg_constraint f
            ON f.conrelid=c.oid AND f.confrelid='public.tenants'::regclass
            WHERE c.relnamespace='public'::regnamespace
            AND c.relname IN ('markets','resort_amenities','seasons','season_windows',
                              'plans','plan_rule_links','cancellation_policies')`).Scan(&tables, &foreignKeys)
		if err != nil || tables != want || (want == 7 && foreignKeys != 3) {
			t.Fatalf("hotel tables %d, tenant references %d: %v", tables, foreignKeys, err)
		}
	}
	check(7)
	for _, name := range []string{"00002_cancellation_policies.sql", "00001_catalog.sql"} {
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
