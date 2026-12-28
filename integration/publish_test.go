package integration

import (
	"context"
	"encoding/base64"
	"encoding/json"
	"errors"
	"io"
	"reflect"
	"testing"

	"example.com/hotel-twin/store/tables"
	"github.com/everything-dies/mechanization-takes-command/platform"
)

func TestEstimateBoard(t *testing.T) {
	h := startHotel(t, nil)
	h.seed(`INSERT INTO public.room_upgrade_options(tenant,id,code,position,board_cents,updated_at)
 VALUES ('a','x','one',1,20,now()),('a','y','two',2,30,now()),('b','z','three',1,40,now());
 ALTER TABLE public.room_upgrade_options ADD CHECK(current_setting('transaction_isolation')='serializable') NOT VALID`)
	const path = "/api/desk/v1/a/room-upgrade-options/estimate-board"
	const body = `{"items":[{"id":"y","boardCents":150},{"id":"z","boardCents":80},{"id":"x","boardCents":100}]}`
	accepted := h.request("a", "POST", path, body, "", 202)
	status := h.waitOperation(path, accepted, "succeeded")
	type item struct{ ID, Status string }
	var got []item
	want := []item{{"y", "saved"}, {"z", "missing"}, {"x", "saved"}}
	if err := json.Unmarshal(status.Result, &got); err != nil || !reflect.DeepEqual(got, want) {
		t.Fatalf("result %s: %v", status.Result, err)
	}
	h.check(`SELECT array_agg(board_cents ORDER BY position)=ARRAY[100,150]::bigint[] FROM public.room_upgrade_options WHERE tenant='a'`)
	h.check(`SELECT board_cents=40 AND version=1 FROM public.room_upgrade_options WHERE tenant='b'`)
}

func TestPublishStayLengthSample(t *testing.T) {
	h := startHotel(t, nil)
	h.seed(`INSERT INTO public.tenants(id,name,region,disabled) VALUES ('off','Off','eu-central',true),('away','Away','west',false);
 INSERT INTO public.stay_length_samples(tenant,id,nights,updated_at) VALUES ('a','short',1,now()),('b','private',8,now())`)
	const path = "/api/v1/franchise/stay-length-sample/publish"
	const body = `{"samples":[{"id":"short","nights":2},{"id":"long","nights":7}]}`
	h.request("a", "POST", path, body, "", 403)
	accepted := h.request("admin", "POST", path, body, "", 202)
	h.waitStatus("admin", path, accepted, "succeeded")
	h.request("b", "GET", accepted.Header().Get("Location"), "", "", 403)
	h.check(`SELECT count(*)=5 AND bool_and(tenant IN ('a','b')) FROM public.stay_length_samples`)
	for _, tenant := range []string{"a", "b"} {
		err := h.store.Transaction(t.Context(), platform.TxOptions{Tenant: tenant}, func(tx platform.Tx) error {
			for id, nights := range map[string]int32{"short": 2, "long": 7, "private": 8} {
				row, err := tables.StayLengthSamples.Get(t.Context(), tx, id)
				if tenant == "a" && id == "private" {
					if !errors.Is(err, platform.ErrNotFound) {
						t.Fatalf("private sample: %v", err)
					}
					continue
				}
				if err != nil {
					return err
				}
				if row.Tenant != tenant || row.Nights != nights {
					t.Fatalf("tenant %s: %+v", tenant, row)
				}
			}
			return nil
		})
		if err != nil {
			t.Fatal(err)
		}
	}
	h.check(`SELECT version=2 FROM public.stay_length_samples WHERE tenant='a' AND id='short'`)
}

func (h hotel) checkFile(ctx context.Context, bucket, name, want string) {
	h.t.Helper()
	reader, _, err := h.files.Open(ctx, bucket, name)
	if err != nil {
		h.t.Fatal(err)
	}
	defer func() { _ = reader.Close() }()
	data, err := io.ReadAll(reader)
	if err != nil || string(data) != want {
		h.t.Fatalf("object %s: unexpected bytes: %v", name, err)
	}
}

func TestPublishVoucherTerms(t *testing.T) {
	h := startHotel(t, nil)
	const path = "/api/v1/brands/a/voucher-terms/publish"
	const csv = "code,terms_text,valid_to\nONE,weekday special,2027-06-30\nTWO,weekend offer,2027-08-31\n"
	h.csvUpload(path, csv, nil, 400)
	accepted := h.csvUpload(path, csv, map[string]string{"validFrom": "2027-01-01"}, 202)
	status := h.waitOperation(path, accepted, "succeeded")
	h.check(`SELECT count(*)=2 AND bool_and(tenant='a' AND valid_from='2027-01-01')
 AND array_agg(terms_text ORDER BY code)=ARRAY['weekday special','weekend offer'] FROM public.voucher_terms`)
	var name string
	err := h.admin.QueryRow(t.Context(), `SELECT substring(input::text from '"(tracked-[^"]+)"') FROM public.tracked_operations
 WHERE tenant='a' AND id=$1 AND input::text LIKE '%imports%' AND input::text LIKE '%2027-01-01%'
 AND input::text NOT LIKE '%weekday special%' AND strpos(input::text,$2)=0`, status.ID, base64.StdEncoding.EncodeToString([]byte(csv))).Scan(&name)
	if err != nil {
		t.Fatal(err)
	}
	h.checkFile(platform.WithFileTenant(t.Context(), "a"), "imports", name, csv)
}
