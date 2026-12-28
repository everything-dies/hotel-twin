package integration

import (
	"bytes"
	"fmt"
	"mime/multipart"
	"net/http/httptest"
	"net/textproto"
	"strings"
	"testing"
)

func TestChannelWeights(t *testing.T) {
	h := startHotel(t, nil)
	upload := func(csv string, want int) *httptest.ResponseRecorder {
		t.Helper()
		var body bytes.Buffer
		writer := multipart.NewWriter(&body)
		part, err := writer.CreatePart(textproto.MIMEHeader{
			"Content-Disposition": {`form-data; name="file"; filename="weights.csv"`},
			"Content-Type":        {"text/csv"},
		})
		if err != nil {
			t.Fatal(err)
		}
		if _, err = part.Write([]byte(csv)); err != nil {
			t.Fatal(err)
		}
		if err = writer.Close(); err != nil {
			t.Fatal(err)
		}
		req := httptest.NewRequestWithContext(t.Context(), "POST", "/api/v1/brands/a/channel-weights", &body)
		req.Header.Set("Authorization", "Bearer a")
		req.Header.Set("Content-Type", writer.FormDataContentType())
		return h.send(req, want)
	}
	const header = "channel_code,weight_bps\n"
	result := decode[struct{ Imported int }](t, upload(header+"direct,6000\nweb,4000\n", 201))
	if result.Imported != 2 {
		t.Fatalf("imported %d", result.Imported)
	}
	h.check(`SELECT count(*)=2 AND bool_and(tenant='a' AND version=1)
		AND array_agg(weight_bps ORDER BY channel_code)=ARRAY[6000,4000] FROM public.channel_weights`)
	h.check(`SELECT count(*)=1 FROM public.outbox_messages WHERE topic='audit' AND tenant='a'
		AND body @> '{"actor":"alice","action":"channel-weights.imported","detail":{"imported":2}}'`)
	upload(header+"direct,1234\nweb,10001\n", 400)
	upload(header+"direct,1234\ndirect,500\n", 400)
	upload(header+"direct,1234\n\"web,900\n", 400)
	var batch strings.Builder
	batch.WriteString(header)
	for i := range 25000 {
		fmt.Fprintf(&batch, "code%d,1\n", i)
	}
	upload(batch.String()+"extra,1\n", 400)
	upload(header+strings.Repeat("x", 10<<20)+",1\n", 413)
	h.check(`SELECT count(*)=2 AND bool_and(version=1) FROM public.channel_weights`)
	h.check(`SELECT count(*)=1 FROM public.outbox_messages WHERE topic='audit'`)
	upload(header+"direct,7500\n", 201)
	h.check(`SELECT weight_bps=7500 AND version=2 FROM public.channel_weights WHERE channel_code='direct'`)
	h.check(`SELECT weight_bps=4000 AND version=1 FROM public.channel_weights WHERE channel_code='web'`)
	upload(batch.String(), 201)
	h.check(`SELECT count(*)=25000 FROM public.channel_weights WHERE tenant='a' AND weight_bps=1`)
}
