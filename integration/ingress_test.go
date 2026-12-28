package integration

import (
	"crypto/rand"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/yaronf/httpsign"
)

func TestEarlyBookingFeed(t *testing.T) {
	h := startHotel(t, nil)
	const path = "/api/v1/feeds/early-booking-rules"
	req := httptest.NewRequestWithContext(t.Context(), "OPTIONS", path, nil)
	req.Header.Set("WebHook-Request-Origin", "hotel.example")
	reply := h.send(req, 200)
	if reply.Header().Get("WebHook-Allowed-Origin") != "hotel.example" {
		t.Fatalf("handshake: %v", reply.Header())
	}

	send := func(id, tenant, body string) {
		t.Helper()
		event := `{"specversion":"1.0","id":"` + id + `","source":"/hotel","type":"early-booking-rules.feed","datacontenttype":"application/json","data":{"tenant":"` + tenant + `","id":"` + id + `","sourceKey":"rooms","payload":` + body + `}}`
		req := httptest.NewRequestWithContext(t.Context(), "POST", path, strings.NewReader(event))
		req.Header.Set("Content-Type", "application/cloudevents+json")
		req.Header.Set("Authorization", "Bearer "+h.pushToken)
		h.send(req, 200)
	}
	for range 2 {
		send("one", "a", `{"leadDays":7}`)
	}
	h.check(`SELECT count(*)=1 FROM public.early_booking_feed_snapshots WHERE tenant='a'`)
	h.check(`SELECT version=1 AND payload='{"leadDays":7}' FROM public.early_booking_latest_snapshots WHERE tenant='a'`)
	send("two", "a", `{"leadDays":14}`)
	send("one", "a", `{"leadDays":7}`)
	send("one", "b", `{"leadDays":21}`)
	h.check(`SELECT count(*)=3 FROM public.early_booking_feed_snapshots`)
	h.check(`SELECT count(*)=2 FROM public.early_booking_latest_snapshots l
        JOIN public.early_booking_feed_snapshots f ON (f.tenant,f.id,f.payload)=(l.tenant,l.snapshot_id,l.payload)
        WHERE (l.tenant='a' AND l.version=2 AND l.payload='{"leadDays":14}')
        OR (l.tenant='b' AND l.version=1 AND l.payload='{"leadDays":21}')`)
	h.check(`SELECT count(*)=3 FROM public.outbox_messages WHERE topic='audit' AND body->>'action'='early-booking-rules.received'`)
}

func TestControlPlanPledges(t *testing.T) {
	h := startHotel(t, nil)
	_, err := h.admin.Exec(t.Context(), `ALTER TABLE public.control_plan_pledges
        ADD CHECK (current_setting('transaction_isolation') = 'serializable');
        INSERT INTO public.trials(tenant,id,name,status,updated_at) VALUES ('a','t','Trial','active',now());
        INSERT INTO public.trial_room_pools(tenant,id,trial_id,name,active,updated_at) VALUES
        ('a','one','t','First',true,now()),('a','two','t','Second',true,now())`)
	if err != nil {
		t.Fatal(err)
	}
	const path = "/api/portal/v1/brands/a/room-pools/control-plan/pledges"
	const body = `{"pledges":[{"roomPoolId":"one","roomsCount":5},{"roomPoolId":"two","roomsCount":7}]}`
	request := func(secret string) *http.Request { return signedRequest(t, path, body, "portal", secret) }
	h.send(request(""), 401)
	h.send(request(rand.Text()+rand.Text()), 401)
	valid := request(h.partnerKey)
	replay := request("")
	replay.Header = valid.Header.Clone()
	h.send(valid, 201)
	h.send(replay, 401)
	h.check(`SELECT count(*)=2 AND sum(rooms_count)=12 AND bool_and(tenant='a' AND partner_id='portal') FROM public.control_plan_pledges`)
	h.check(`SELECT count(*)=1 FROM public.outbox_messages WHERE topic='audit' AND body->>'action'='control-plan-pledges.created'`)
}

func signedRequest(t *testing.T, path, body, partner, secret string) *http.Request {
	t.Helper()
	req := httptest.NewRequestWithContext(t.Context(), "POST", path, strings.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	if secret == "" {
		return req
	}
	digest, err := httpsign.GenerateContentDigestHeader(&req.Body, []string{"sha-256"})
	if err != nil {
		t.Fatal(err)
	}
	req.Header.Set("Content-Digest", digest)
	signer, err := httpsign.NewHMACSHA256Signer([]byte(secret), httpsign.NewSignConfig().SetKeyID(partner).SetNonce(rand.Text()), httpsign.Headers("@method", "@path", "@query", "content-digest"))
	if err != nil {
		t.Fatal(err)
	}
	input, signature, err := httpsign.SignRequest(partner, *signer, req)
	if err != nil {
		t.Fatal(err)
	}
	req.Header.Set("Signature-Input", input)
	req.Header.Set("Signature", signature)
	return req
}
