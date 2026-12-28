package integration

import (
	"context"
	"net/url"
	"strings"
	"testing"
	"time"

	"github.com/everything-dies/mechanization-takes-command/platform"
)

func TestEffectiveRates(t *testing.T) {
	h := startHotel(t, nil)
	h.seed(`INSERT INTO public.plans(tenant,id,name,status,rate_code_hash,effective_rates_ref,updated_at)
 VALUES ('a','p','A','active','a','rates.txt',now()),('b','p','B','active','b','rates.txt',now())`)
	for _, brand := range []string{"a", "b"} {
		ctx := platform.WithFileTenant(t.Context(), brand)
		if _, err := h.files.Save(ctx, "templates", "rates.txt", strings.NewReader("Rates for "+brand), platform.FileInfo{}, platform.SaveOptions{}); err != nil {
			t.Fatal(err)
		}
	}
	for _, brand := range []string{"a", "b"} {
		path := "/api/v3/brands/" + brand + "/plans/p/effective-rates"
		out := decode[struct{ Text string }](t, h.request(brand, "GET", path, "", "", 200))
		if out.Text != "Rates for "+brand {
			t.Fatalf("wrong rates: %s", out.Text)
		}
	}
}

type signedFiles struct {
	platform.Files
	name string
	link string
	ttl  time.Duration
}

func (s *signedFiles) SignedURL(ctx context.Context, bucket, name string, ttl time.Duration) (string, error) {
	s.name, s.ttl = name, ttl
	link, err := s.Files.SignedURL(ctx, bucket, name, ttl)
	s.link = link
	return link, err
}

func TestGroupBookingBlocks(t *testing.T) {
	var files signedFiles
	h := startHotel(t, nil, func(deps *platform.Dependencies) { files.Files = deps.Files; deps.Files = &files })
	h.seed(`INSERT INTO public.plans(tenant,id,name,status,rate_code_hash,updated_at) VALUES ('a','p','A','active','hash',now())`)
	const path = "/api/v3/brands/a/plans/p/group-bookings/blocks"
	submitted := h.request("a", "POST", path, "{}", "request", 202)
	run := decode[platform.Status](t, submitted)
	if run.ID == "" || run.State != "running" || submitted.Header().Get("Location") != "" {
		t.Fatalf("submission: %+v", run)
	}
	h.check(`SELECT job_id=0 AND job_queue='' AND started_at=accepted_at FROM public.flow_runs WHERE id=$1`, run.ID)
	const callback = "/api/v3/brands/a/group-bookings/requests"
	const partner = "group-booking-partner"
	body := `{"runId":"` + run.ID + `","available":12}`
	h.send(signedRequest(t, callback, body, partner, ""), 401)
	h.send(signedRequest(t, callback, "{}", partner, h.partnerKey), 400)
	h.send(signedRequest(t, strings.Replace(callback, "/a/", "/b/", 1), body, partner, h.partnerKey), 404)
	valid := signedRequest(t, callback, body, partner, h.partnerKey)
	replay := signedRequest(t, callback, body, partner, "")
	replay.Header = valid.Header.Clone()
	done := decode[platform.Status](t, h.send(valid, 200))
	if done.ID != run.ID || done.State != "completed" {
		t.Fatalf("callback: %+v", done)
	}
	h.send(replay, 401)
	h.send(signedRequest(t, callback, body, partner, h.partnerKey), 200)
	h.check(`SELECT count(*)=1 FROM public.outbox_messages WHERE tenant='a' AND topic='group-booking.completed' AND body->>'blockId'=$1`, run.ID)
	availability := "/api/v3/brands/a/plans/group-bookings/blocks/" + run.ID + "/availability"
	h.request("b", "GET", strings.Replace(availability, "/a/", "/b/", 1), "", "", 404)
	out := decode[struct{ URL string }](t, h.request("reader", "GET", availability, "", "", 200))
	link, err := url.Parse(out.URL)
	if err != nil || link.Host != "files.invalid" || link.RawQuery == "" || out.URL != files.link || files.name == "" || files.ttl != time.Minute {
		t.Fatal("expected the signed one-minute link for the callback file")
	}
	h.checkFile(platform.WithFileTenant(t.Context(), "a"), "results", files.name, body)
}
