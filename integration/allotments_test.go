package integration

import (
	"context"
	"testing"
	"time"

	"github.com/everything-dies/mechanization-takes-command/platform"
)

type allotmentSink chan struct{}

func (s allotmentSink) Lookup(string) (platform.Sink, bool) { return s, true }
func (s allotmentSink) Send(ctx context.Context, _ platform.Outbound, d platform.Delivery) error {
	if d.Sink != "allotment-requests" {
		return nil
	}
	select {
	case <-s:
		return platform.ErrRejected
	case <-ctx.Done():
		return ctx.Err()
	}
}

func TestAllotmentFlow(t *testing.T) {
	refuse := make(allotmentSink, 1)
	defer close(refuse)
	h := startHotel(t, nil, func(deps *platform.Dependencies) {
		deps.Sinks = refuse
		deps.Intervals["retainSent"] = 90 * 24 * time.Hour
		deps.Intervals["alertAfter"] = time.Hour
		deps.Intervals["alertEvery"] = time.Hour
	})
	h.seed(`INSERT INTO public.allotments(tenant,id,item_code,status,sort_order,updated_at)
 VALUES ('a','room','one','active',1,now()),('b','room','one','active',1,now())`)
	const path = "/api/v1/brands/a/allotments"
	const body = `{"allotmentId":"room","mode":"standard"}`
	submitted := h.request("a", "POST", path, body, "first", 202)
	run := decode[platform.Status](t, submitted)
	location := submitted.Header().Get("Location")
	if run.ID == "" || location != path+"/"+run.ID {
		t.Fatal("missing status route")
	}
	h.request("a", "POST", path, body, "second", 409)
	h.request("a", "DELETE", location, "", "", 409)
	h.request("b", "DELETE", "/api/v1/brands/b/allotments/"+run.ID, "", "", 404)
	h.check(`SELECT count(*)=1 FROM public.outbox_messages WHERE topic='allotment.requested' AND body->>'runId'=$1`, run.ID)
	checkRun := func(state string, guarded bool) {
		t.Helper()
		var list = decode[struct {
			Runs []struct {
				ID, State, AllotmentID string
				Guarded                bool
			}
		}](t, h.request("reader", "GET", path, "", "", 200))
		if len(list.Runs) != 1 || list.Runs[0].ID != run.ID || list.Runs[0].AllotmentID != "room" || list.Runs[0].Guarded != guarded || list.Runs[0].State != state {
			t.Fatalf("runs %+v", list)
		}
		h.check(`SELECT r.status=$2 AND (a.active_run_id IS NOT DISTINCT FROM CASE WHEN $3 THEN r.id END)
 FROM public.allotment_runs r JOIN public.allotments a ON (a.tenant,a.id)=(r.tenant,r.allotment_id)
 WHERE r.tenant='a' AND r.id=$1`, run.ID, state, guarded)
	}
	checkRun("pending", true)
	refuse <- struct{}{}
	deadline := time.Now().Add(20 * time.Second)
	for {
		status := decode[platform.Status](t, h.request("reader", "GET", location, "", "", 200))
		if status.State == "failed" {
			break
		}
		if time.Now().After(deadline) {
			t.Fatalf("waiting for refusal: %+v", status)
		}
		time.Sleep(20 * time.Millisecond)
	}
	checkRun("failed", false)
	h.request("a", "DELETE", location, "", "", 200)
	h.request("reader", "GET", location, "", "", 404)
	h.request("a", "DELETE", location, "", "", 404)
	h.check(`SELECT NOT EXISTS(SELECT FROM public.allotment_runs) AND NOT EXISTS(SELECT FROM public.flow_run_tenants WHERE run_id=$1)`, run.ID)
}
