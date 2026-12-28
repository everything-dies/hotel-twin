package integration

import (
	"strings"
	"testing"
)

func TestTrialHistory(t *testing.T) {
	h := startHotel(t, nil)
	h.seed(`INSERT INTO public.trials(tenant,id,name,status,updated_at) VALUES
 ('a','x','First','active',now()),('a','y','Second','active',now()),('b','x','Other','active',now());
 INSERT INTO public.trial_revisions(tenant,id,trial_id,revision,snapshot,created_at)
 SELECT tenant,id,id,1,jsonb_build_object('name',name),now() FROM public.trials`)
	check := func(token, brand, trial, want string) {
		t.Helper()
		path := "/api/v1/brands/" + brand + "/trials/history/" + trial
		result := decode[struct {
			Revisions []struct{ Snapshot struct{ Name string } }
		}](t, h.request(token, "GET", path, "", "", 200))
		if len(result.Revisions) != 1 || result.Revisions[0].Snapshot.Name != want {
			t.Fatalf("%s: %+v", path, result)
		}
	}
	check("a", "a", "x", "First")
	h.seed(`UPDATE public.trial_revisions SET snapshot='{"name":"new"}' WHERE tenant='a' AND id='x'`)
	check("a", "a", "x", "First")
	check("a", "a", "y", "Second")
	check("b", "b", "x", "Other")
	h.seed(`UPDATE public.trial_revisions SET snapshot='{}'`)
	check("a", "a", "y", "Second")
	check("b", "b", "x", "Other")
	h.request("b", "GET", "/api/v1/brands/a/trials/history/x", "", "", 403)
}

func TestDeleteTestArmBindings(t *testing.T) {
	h := startHotel(t, nil)
	h.seed(`INSERT INTO public.trials(tenant,id,name,status,updated_at) VALUES
 ('a','t','First','active',now()),('b','t','Other','active',now());
 INSERT INTO public.test_arm_bindings(tenant,id,trial_id,arm_code,room_code,updated_at) VALUES
 ('a','x','t','arm','1',now()),('a','y','t','arm','2',now()),
 ('a','keep','t','arm','3',now()),('b','x','t','arm','1',now())`)
	const path = "/api/v1/brands/a/test-arm-binding"
	const body = `["x","y","unknown"]`
	h.request("reader", "DELETE", path, body, "", 403)
	h.request("a", "DELETE", path, `["x",1]`, "", 400)
	h.request("a", "DELETE", path, body+strings.Repeat(" ", 1<<20), "", 413)
	h.check(`SELECT count(*)=4 FROM public.test_arm_bindings`)
	out := decode[struct{ Deleted int }](t, h.request("a", "DELETE", path, body, "", 200))
	if out.Deleted != 2 {
		t.Fatalf("deleted %d", out.Deleted)
	}
	h.check(`SELECT count(*)=2 AND bool_and((tenant,id) IN (('a','keep'),('b','x'))) FROM public.test_arm_bindings`)
	h.check(`SELECT count(*)=1 AND bool_and(tenant='a' AND body @> '{"actor":"alice","action":"test-arm-bindings.deleted","detail":{"deleted":2}}') FROM public.outbox_messages WHERE topic='audit'`)
}
