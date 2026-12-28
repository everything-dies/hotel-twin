package integration

import (
	"encoding/json"
	"net/http"
	"testing"

	"github.com/everything-dies/mechanization-takes-command/platform"
)

func TestQuotePreview(t *testing.T) {
	server := http.NewServeMux()
	server.HandleFunc("POST /v1/preview", func(w http.ResponseWriter, r *http.Request) {
		var input struct {
			Tenant  string
			Payload struct{ Nights int }
		}
		if err := json.NewDecoder(r.Body).Decode(&input); err != nil || input.Tenant != "a" || input.Payload.Nights != 2 {
			t.Errorf("quote request %+v: %v", input, err)
		}
		platform.WriteJSON(w, 200, map[string]any{"currency": "EUR", "amountCents": 27000})
	})
	h := startHotel(t, server)
	const path = "/api/v1/brands/a/quote-engine/preview"
	h.request("reader", "POST", path, `{}`, "", 400)
	result := decode[struct {
		Currency    string
		AmountCents int64
	}](t, h.request("reader", "POST", path, `{"payload":{"nights":2}}`, "", 200))
	if result.Currency != "EUR" || result.AmountCents != 27000 {
		t.Fatalf("quote %+v", result)
	}
	h.check(`SELECT count(*)=0 FROM public.outbox_messages`)
}

func TestRoomClassUpgrades(t *testing.T) {
	h := startHotel(t, nil)
	if _, err := h.admin.Exec(t.Context(), `ALTER TABLE public.room_class_upgrades
        ADD CHECK (current_setting('transaction_isolation') = 'serializable')`); err != nil {
		t.Fatal(err)
	}
	const path = "/api/v2/brands/a/room-class-upgrades"
	const body = `{"name":"View","ranks":["garden","sea"]}`
	h.request("reader", "POST", path, body, "", 403)
	h.request("a", "POST", path, `{"name":"View","ranks":["sea","sea"]}`, "", 400)
	for _, tc := range []struct {
		tenant   string
		position int
	}{{"a", 1}, {"a", 2}, {"b", 1}} {
		created := decode[struct {
			ID       string
			Position int
		}](t, h.request(tc.tenant, "POST", "/api/v2/brands/"+tc.tenant+"/room-class-upgrades", body, "", 201))
		if created.ID == "" || created.Position != tc.position {
			t.Fatalf("upgrade %+v", created)
		}
		h.check(`SELECT array_agg(room_class_code ORDER BY rank_order)=ARRAY['garden','sea']
        FROM public.room_class_upgrade_ranks WHERE tenant=$1 AND upgrade_id=$2`, tc.tenant, created.ID)
		h.check(`SELECT count(*)=1 FROM public.outbox_messages m JOIN public.outbox_deliveries d
        ON (m.tenant,m.id)=(d.tenant,d.message_id) WHERE m.tenant=$1 AND m.topic='room-class-upgrade.v2-created'
        AND m.body->>'id'=$2 AND d.sink='upgrade-events' AND d.state='pending'`, tc.tenant, created.ID)
		h.check(`SELECT count(*)=1 FROM public.outbox_messages WHERE tenant=$1 AND topic='audit'
        AND body->>'action'='room-class-upgrade.created' AND body->>'subject'=$2`, tc.tenant, "room_class_upgrades/"+created.ID)
	}
}
