package integration

import (
	"context"
	"fmt"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/everything-dies/mechanization-takes-command/platform"
)

func (h hotel) waitOperation(path string, accepted *httptest.ResponseRecorder, want string) platform.Status {
	h.t.Helper()
	return h.waitStatus("reader", path, accepted, want)
}

func (h hotel) waitStatus(token, path string, accepted *httptest.ResponseRecorder, want string) platform.Status {
	h.t.Helper()
	location := accepted.Header().Get("Location")
	result := decode[struct{ Operation string }](h.t, accepted)
	if result.Operation == "" || location != path+"/"+result.Operation {
		h.t.Fatalf("operation %s: %s", location, accepted.Body)
	}
	deadline := time.Now().Add(20 * time.Second)
	for {
		status := decode[platform.Status](h.t, h.request(token, "GET", location, "", "", 200))
		if status.State == want && status.FinishedAt != nil {
			if want == "failed" && (status.Error == nil || status.Error.Code != "refused") {
				h.t.Fatalf("expected refusal, got %+v", status)
			}
			return status
		}
		if status.State == "failed" || status.State == "succeeded" || time.Now().After(deadline) {
			h.t.Fatalf("wanted %s for %s, got %+v", want, location, status)
		}
		time.Sleep(20 * time.Millisecond)
	}
}

func TestAllotmentOrder(t *testing.T) {
	h := startHotel(t, nil)
	if _, err := h.admin.Exec(t.Context(), `INSERT INTO public.allotments
		(tenant,id,item_code,status,sort_order,active_run_id,updated_at) VALUES
		('a','c','c','active',9,NULL,now()),('a','b','b','active',9,NULL,now()),
		('a','a','a','active',1,NULL,now()),('b','b','b','active',9,NULL,now()),
		('a','d','d','active',10,'open',now())`); err != nil {
		t.Fatal(err)
	}
	const path = "/api/v1/brands/a/allotments/order"
	h.request("reader", "PUT", path, "{}", "", 403)
	accepted := h.request("a", "PUT", path, "{}", "", 202)
	h.waitOperation(path, accepted, "succeeded")
	h.check(`SELECT count(*)=1 FROM public.river_job WHERE queue='repair-allotment-order' AND state='completed' AND attempt=1`)
	h.request("b", "GET", strings.Replace(accepted.Header().Get("Location"), "/a/", "/b/", 1), "", "", 404)
	h.check(`SELECT count(*)=1 FROM public.outbox_messages WHERE topic='audit' AND tenant='a'
		AND body @> '{"actor":"alice","action":"allotments.ordered","subject":"allotments"}'`)
	h.waitOperation(path, h.request("a", "PUT", path, "{}", "", 202), "succeeded")
	h.check(`SELECT count(*)=1 AND bool_and(tenant='a' AND version=2) FROM public.allotment_orders`)
	h.check(`SELECT array_agg(sort_order ORDER BY id)=ARRAY[1,2,3,10]
		AND array_agg(version ORDER BY id)=ARRAY[1,2,2,1]::bigint[] FROM public.allotments WHERE tenant='a'`)
	h.check(`SELECT version=1 AND sort_order=9 FROM public.allotments WHERE tenant='b'`)
}

type inviteSink chan string

func (s inviteSink) Lookup(_ string) (platform.Sink, bool) { return s, true }

func (s inviteSink) Send(ctx context.Context, event platform.Outbound, delivery platform.Delivery) error {
	if delivery.Sink == "audit" {
		return nil
	}
	select {
	case s <- event.DeliveryKey(delivery) + " " + platform.TraceID(ctx) + " " + string(event.Body):
		return nil
	case <-ctx.Done():
		return ctx.Err()
	}
}

func TestResendRoomPoolInvites(t *testing.T) {
	received := make(inviteSink, 2)
	h := startHotel(t, nil, func(deps *platform.Dependencies) {
		deps.Sinks = received
		deps.Intervals["retainSent"] = 90 * 24 * time.Hour
		deps.Intervals["alertAfter"] = time.Hour
		deps.Intervals["alertEvery"] = time.Hour
	})
	if _, err := h.admin.Exec(t.Context(), `INSERT INTO public.outbox_messages
		(tenant,id,topic,body,body_bytes,trace_id,attempt,region) VALUES
		('a','old','room-pool-invites','{}','{}','old',0,'eu-central'),
		('a','invite','room-pool-invites','{"member":"m"}','{ "member": "m" }','original',0,'eu-central'),
		('b','invite','room-pool-invites','{}','{}','other',0,'eu-central');
		INSERT INTO public.outbox_deliveries (tenant,id,message_id,sink,job_id,state) VALUES
		('a','first','invite','room-pool-invites',901,'sent'),
		('a','wrong','invite','upgrade-events',902,'sent'),
		('b','other','invite','room-pool-invites',903,'sent'),
		('a','expired','old','room-pool-invites',904,'sent');
		UPDATE public.outbox_deliveries SET created_at=now()-interval '91 days' WHERE id='expired';
		UPDATE public.outbox_deliveries SET created_at=now()-interval '89 days' WHERE id='first'`); err != nil {
		t.Fatal(err)
	}
	const path = "/api/v1/brands/a/room-pools/members/invite"
	const body = `{"deliveryIds":["first"],"reason":"member request"}`
	h.request("a", "POST", path, body, "", 400)
	h.request("a", "POST", path, strings.Replace(body, "member request", " ", 1), "empty", 400)
	h.request("a", "POST", path, strings.Replace(body, `"first"`, strings.Repeat(`"id",`, 1000)+`"first"`, 1), "many", 400)
	for _, id := range []string{"expired", "wrong", "other", "missing", "first"} {
		batch := fmt.Sprintf(`{"deliveryIds":["first",%q],"reason":"retry"}`, id)
		h.waitOperation(path, h.request("a", "POST", path, batch, id, 202), "failed")
	}
	h.check(`SELECT count(*)=0 FROM public.outbox_deliveries WHERE replay_number>0`)
	accepted := h.request("a", "POST", path, body, "resend", 202)
	h.waitOperation(path, accepted, "succeeded")
	repeat := h.request("a", "POST", path, body, "resend", 202)
	if accepted.Header().Get("Location") != repeat.Header().Get("Location") || accepted.Body.String() != repeat.Body.String() {
		t.Fatal("duplicate did not return original acceptance")
	}
	h.request("a", "POST", path, strings.Replace(body, "member request", "different", 1), "resend", 422)
	select {
	case got := <-received:
		if got != `invite:room-pool-invites original { "member": "m" }` {
			t.Fatalf("delivery: %s", got)
		}
	case <-time.After(10 * time.Second):
		t.Fatal("missing invitation delivery")
	}
	deadline := time.Now().Add(10 * time.Second)
	for {
		var sent bool
		err := h.admin.QueryRow(t.Context(), `SELECT d.state='sent' AND j.state='completed' FROM public.outbox_deliveries d
			JOIN public.river_job j ON j.id=d.job_id WHERE d.replay_number=1 AND d.sink='room-pool-invites'
			AND d.tenant='a' AND d.message_id='invite' AND d.id<>'first'`).Scan(&sent)
		if err != nil || time.Now().After(deadline) {
			t.Fatalf("waiting for replay commit: %v", err)
		}
		if sent {
			break
		}
		time.Sleep(20 * time.Millisecond)
	}
	h.check(`SELECT count(*)=1 FROM public.outbox_deliveries WHERE replay_number>0`)
	h.check(`SELECT count(*)=3 FROM public.outbox_deliveries WHERE replay_number=0 AND state='sent' AND job_id BETWEEN 901 AND 903`)
	h.check(`SELECT count(*)=1 AND bool_and(tenant='a' AND body @>
		'{"actor":"alice","action":"room-pool-invites.resent","subject":"first","detail":{"reason":"member request","replayNumber":1}}')
		FROM public.outbox_messages WHERE topic='audit'`)
}
