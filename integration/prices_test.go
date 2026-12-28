package integration

import (
	"fmt"
	"strings"
	"testing"
	"time"

	createprice "example.com/hotel-twin/features/create-upgrade-price"
	"example.com/hotel-twin/store/tables"
	"github.com/everything-dies/mechanization-takes-command/platform"
)

const pricePath = "/api/v1/brands/a/upgrade-prices"

func TestUpgradePrices(t *testing.T) {
	h := startHotel(t, nil)
	const body = `{"name":"View","currency":"EUR","items":[
		{"roomClassCode":"sea","stayDate":"2027-01-01","amountCents":1200},
		{"roomClassCode":"sea","stayDate":"2027-01-02","amountCents":1600}]}`
	h.request("reader", "POST", pricePath, body, "", 403)
	h.request("a", "POST", pricePath, strings.Replace(body, "01-01", "02-30", 1), "", 400)
	h.request("a", "POST", pricePath, strings.Replace(body, "01-01", "01-02", 1), "", 409)
	h.check(`SELECT count(*)=0 FROM public.upgrade_prices`)
	created := decode[createprice.Output](t, h.request("a", "POST", pricePath, body, "", 201))
	if created.ID == "" || created.Count != 2 || created.Version != 1 {
		t.Fatalf("created %+v", created)
	}
	h.request("a", "POST", pricePath, body, "", 409)
	h.request("b", "POST", "/api/v1/brands/b/upgrade-prices", body, "", 201)
	h.check(`SELECT count(*)=1 FROM public.outbox_messages WHERE tenant='a' AND topic='audit'
		AND body->>'subject'=$1 AND body @> '{"actor":"alice","action":"upgrade-price.created","detail":{"count":2}}'`, "upgrade_prices/"+created.ID)
	h.check(`SELECT array_agg(amount_cents ORDER BY stay_date)=ARRAY[1200,1600]::bigint[] AND bool_and(version=1)
		FROM public.upgrade_price_items WHERE tenant='a' AND upgrade_price_id=$1`, created.ID)

	ctx := t.Context()
	// Use the same keys in both brands so the replacement must rely on tenant scoping.
	if _, err := h.admin.Exec(ctx, `INSERT INTO public.upgrade_prices (tenant,id,name,currency,updated_at)
		VALUES ('b',$1,'Other','EUR',now())`, created.ID); err != nil {
		t.Fatal(err)
	}
	if _, err := h.admin.Exec(ctx, `INSERT INTO public.upgrade_price_items
		SELECT 'b',id,version,upgrade_price_id,room_class_code,stay_date,amount_cents FROM public.upgrade_price_items
		WHERE tenant='a'`); err != nil {
		t.Fatal(err)
	}
	items := tables.UpgradePriceItems
	filter := items.C.UpgradePriceID.Is(created.ID)
	err := h.store.Transaction(ctx, platform.TxOptions{Tenant: "a"}, func(tx platform.Tx) error {
		rows, err := items.Find(ctx, tx, filter, items.C.StayDate.Up())
		if err != nil {
			return err
		}
		if len(rows) != 2 {
			return fmt.Errorf("visible items: %d", len(rows))
		}
		row, err := items.Put(ctx, tx, rows[0], platform.Any)
		if err != nil {
			return err
		}
		if row.Version != 2 {
			return fmt.Errorf("upsert version: %d", row.Version)
		}
		row.AmountCents = 1900
		return items.Replace(ctx, tx, filter, []tables.UpgradePriceItem{row})
	})
	if err != nil {
		t.Fatal(err)
	}
	h.check(`SELECT count(*)=1 AND bool_and(version=3 AND amount_cents=1900)
		FROM public.upgrade_price_items WHERE tenant='a' AND upgrade_price_id=$1`, created.ID)
	h.check(`SELECT count(*)=2 AND bool_and(version=1) AND sum(amount_cents)=2800
		FROM public.upgrade_price_items WHERE tenant='b' AND upgrade_price_id=$1`, created.ID)
}

func TestBulkUpgradePrices(t *testing.T) {
	h := startHotel(t, nil)
	h.check(`SELECT current_setting('server_version_num')::int / 10000 = 17`)
	var body strings.Builder
	body.WriteString(`{"name":"Bulk","currency":"EUR","items":[`)
	for i := range 100000 {
		if i > 0 {
			body.WriteByte(',')
		}
		fmt.Fprintf(&body, `{"roomClassCode":"r%d","stayDate":"2027-02-01","amountCents":%d}`, i, i)
	}
	h.request("a", "POST", pricePath, body.String()+`,{"roomClassCode":"extra","stayDate":"2027-02-01","amountCents":1}]}`, "", 400)
	start := time.Now()
	h.request("a", "POST", pricePath, body.String()+`]}`, "", 201)
	t.Logf("100000 items under RLS including HTTP and commit: %s", time.Since(start))
	h.check(`SELECT count(*)=100000 AND sum(amount_cents)=4999950000 AND bool_and(version=1 AND tenant='a')
		FROM public.upgrade_price_items`)
	h.check(`SELECT count(*)=1 AND bool_and(body->'detail'->>'count'='100000') FROM public.outbox_messages WHERE topic='audit'`)
}
