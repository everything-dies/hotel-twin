package integration

import (
	"bytes"
	"crypto/rand"
	"fmt"
	"mime/multipart"
	"net/http"
	"net/http/httptest"
	"net/textproto"
	"strings"
	"testing"

	"github.com/everything-dies/mechanization-takes-command/platform"
	"github.com/open-feature/go-sdk/openfeature/isolated"
	"github.com/open-feature/go-sdk/openfeature/memprovider"
	"github.com/yaronf/httpsign"
)

func TestM5_F05_PagedSearchAndFilters(t *testing.T) {
	h := startHotel(t, nil)

	// Seed plans for tenant a and tenant b
	h.seed(`INSERT INTO public.plans (tenant, id, name, status, rate_code_hash, updated_at) VALUES
		('a', 'plan-1', 'Alpha Plan', 'active', 'hash1', now()),
		('a', 'plan-2', 'Beta Plan', 'draft', 'hash2', now()),
		('a', 'plan-3', 'Gamma Plan', 'active', 'hash3', now()),
		('b', 'plan-b', 'Tenant B Plan', 'active', 'hashb', now())`)

	// 1. Paged query with limit=2 (Row 60: plans imports search)
	pagedBody := `{"limit": 2}`
	resp1 := h.request("a", http.MethodPost, "/api/v1/brands/a/plans/imports", pagedBody, "", http.StatusOK)
	page1 := decode[struct {
		Items []struct {
			ID     string `json:"id"`
			Name   string `json:"name"`
			Status string `json:"status"`
		} `json:"items"`
		NextCursor string `json:"nextCursor"`
	}](t, resp1)

	if len(page1.Items) != 2 || page1.Items[0].ID != "plan-1" || page1.Items[1].ID != "plan-2" {
		t.Fatalf("unexpected page 1 items: %+v", page1.Items)
	}
	if page1.NextCursor != "plan-2" {
		t.Fatalf("expected nextCursor plan-2, got %q", page1.NextCursor)
	}

	// Fetch next page using cursor
	pagedBody2 := fmt.Sprintf(`{"limit": 2, "cursor": %q}`, page1.NextCursor)
	resp2 := h.request("a", http.MethodPost, "/api/v1/brands/a/plans/imports", pagedBody2, "", http.StatusOK)
	page2 := decode[struct {
		Items []struct {
			ID string `json:"id"`
		} `json:"items"`
		NextCursor string `json:"nextCursor"`
	}](t, resp2)

	if len(page2.Items) != 1 || page2.Items[0].ID != "plan-3" {
		t.Fatalf("unexpected page 2 items: %+v", page2.Items)
	}
	if page2.NextCursor != "" {
		t.Fatalf("expected empty nextCursor on last page, got %q", page2.NextCursor)
	}

	// Cross-tenant isolation check: Tenant A should never see plan-b
	for _, it := range page1.Items {
		if it.ID == "plan-b" {
			t.Fatal("tenant A saw tenant B plan")
		}
	}
	if page2.Items[0].ID == "plan-b" {
		t.Fatal("tenant A saw tenant B plan on page 2")
	}

	// Filter query: status = 'draft'
	draftFilter := `{"status": "draft"}`
	respFilter := h.request("a", http.MethodPost, "/api/v1/brands/a/plans/imports", draftFilter, "", http.StatusOK)
	filterRes := decode[struct {
		Items []struct {
			ID     string `json:"id"`
			Status string `json:"status"`
		} `json:"items"`
	}](t, respFilter)
	if len(filterRes.Items) != 1 || filterRes.Items[0].ID != "plan-2" || filterRes.Items[0].Status != "draft" {
		t.Fatalf("unexpected filter results: %+v", filterRes.Items)
	}

	// 2. GET paged search (Row 98: loyalty-exclusions)
	h.seed(`INSERT INTO public.loyalty_exclusions (tenant, id, name, updated_at) VALUES
		('a', 'lex-1', 'Gold Exclusion', now()),
		('a', 'lex-2', 'Silver Exclusion', now()),
		('b', 'lex-b', 'Tenant B Exclusion', now())`)

	getResp1 := h.request("a", http.MethodGet, "/api/v1/brands/a/loyalty-exclusions?limit=1", "", "", http.StatusOK)
	getPage1 := decode[struct {
		Items []struct {
			ID   string `json:"id"`
			Name string `json:"name"`
		} `json:"items"`
		NextCursor string `json:"nextCursor"`
	}](t, getResp1)

	if len(getPage1.Items) != 1 || getPage1.Items[0].ID != "lex-1" || getPage1.NextCursor != "lex-1" {
		t.Fatalf("unexpected GET page 1: %+v", getPage1)
	}

	getResp2 := h.request("a", http.MethodGet, "/api/v1/brands/a/loyalty-exclusions?limit=1&cursor=lex-1", "", "", http.StatusOK)
	getPage2 := decode[struct {
		Items []struct {
			ID string `json:"id"`
		} `json:"items"`
		NextCursor string `json:"nextCursor"`
	}](t, getResp2)

	if len(getPage2.Items) != 1 || getPage2.Items[0].ID != "lex-2" || getPage2.NextCursor != "" {
		t.Fatalf("unexpected GET page 2: %+v", getPage2)
	}

	// 3. POST paged trials search (Row 209)
	h.seed(`INSERT INTO public.trials (tenant, id, name, status, updated_at) VALUES
		('a', 'trial-1', 'Trial One', 'active', now()),
		('a', 'trial-2', 'Trial Two', 'paused', now())`)

	trialResp := h.request("a", http.MethodPost, "/api/v1/brands/a/trials", `{"status":"active"}`, "", http.StatusOK)
	trialList := decode[struct {
		Items []struct {
			ID     string `json:"id"`
			Status string `json:"status"`
		} `json:"items"`
	}](t, trialResp)
	if len(trialList.Items) != 1 || trialList.Items[0].ID != "trial-1" {
		t.Fatalf("unexpected trials: %+v", trialList.Items)
	}
}

func TestM5_F06_AnswerCachedRead(t *testing.T) {
	h := startHotel(t, nil)

	// Row 211: POST /api/v1/brands/{t}/trials/history/restore
	h.seed(`INSERT INTO public.trials (tenant, id, name, status, updated_at) VALUES ('a', 'trial-c', 'Cache Trial', 'active', now())`)
	h.seed(`INSERT INTO public.trial_revisions (tenant, id, trial_id, revision, snapshot, created_at) VALUES
		('a', 'rev-1', 'trial-c', 1, '{"v":1}', now())`)

	body := `{"trialId": "trial-c"}`
	resp1 := h.request("a", http.MethodPost, "/api/v1/brands/a/trials/history/restore", body, "", http.StatusOK)
	out1 := decode[struct {
		TrialID   string `json:"trialId"`
		Revisions []struct {
			Revision int32 `json:"revision"`
		} `json:"revisions"`
	}](t, resp1)

	if out1.TrialID != "trial-c" || len(out1.Revisions) != 1 || out1.Revisions[0].Revision != 1 {
		t.Fatalf("unexpected first response: %+v", out1)
	}

	// Directly delete the row from PostgreSQL to prove second call hits process cache
	_, err := h.admin.Exec(t.Context(), `DELETE FROM public.trial_revisions WHERE trial_id='trial-c'`)
	if err != nil {
		t.Fatal(err)
	}

	resp2 := h.request("a", http.MethodPost, "/api/v1/brands/a/trials/history/restore", body, "", http.StatusOK)
	out2 := decode[struct {
		TrialID   string `json:"trialId"`
		Revisions []struct {
			Revision int32 `json:"revision"`
		} `json:"revisions"`
	}](t, resp2)

	if out2.TrialID != "trial-c" || len(out2.Revisions) != 1 || out2.Revisions[0].Revision != 1 {
		t.Fatalf("expected cached response after DB row deletion, got: %+v", out2)
	}
}

func TestM5_F07_StayLengthBands_FileAndFlag(t *testing.T) {
	// 1. Default: flag is OFF -> reads from templates bucket file
	h := startHotel(t, nil)
	fileBands := `[{"id":"band-file","label":"File Band","minNights":1,"maxNights":7,"active":true}]`
	ctx := platform.WithFileTenant(t.Context(), "a")
	if _, err := h.files.Save(ctx, "templates", "stay-length-bands.json", strings.NewReader(fileBands), platform.FileInfo{}, platform.SaveOptions{}); err != nil {
		t.Fatal(err)
	}

	respFile := h.request("a", http.MethodGet, "/api/v1/brands/a/stay-length/bands", "", "", http.StatusOK)
	outFromFile := decode[struct {
		Source string `json:"source"`
		Bands  []struct {
			ID    string `json:"id"`
			Label string `json:"label"`
		} `json:"bands"`
	}](t, respFile)

	if outFromFile.Source != "templates" || len(outFromFile.Bands) != 1 || outFromFile.Bands[0].ID != "band-file" {
		t.Fatalf("expected file bands: %+v", outFromFile)
	}

	// 2. With flag ON: reads from stay_length_bands table
	flagsWithTable := func(t *testing.T) flagClient {
		tCtx := t.Context()
		api := isolated.NewAPI()
		provider := memprovider.NewInMemoryProvider(map[string]memprovider.InMemoryFlag{
			"stay-length-bands-from-table": {State: memprovider.Enabled, DefaultVariant: "on", Variants: map[string]any{"on": true}},
		})
		if err := api.SetProviderAndWait(tCtx, provider); err != nil {
			t.Fatal(err)
		}
		return flagClient{api.NewClient()}
	}

	h2 := startHotel(t, nil, func(deps *platform.Dependencies) {
		deps.Flags = flagsWithTable(t)
	})
	h2.seed(`INSERT INTO public.stay_length_bands (tenant, id, label, min_nights, max_nights, active, updated_at) VALUES
		('a', 'band-tbl', 'Table Band', 2, 14, true, now())`)

	respTbl := h2.request("a", http.MethodGet, "/api/v1/brands/a/stay-length/bands", "", "", http.StatusOK)
	outFromTbl := decode[struct {
		Source string `json:"source"`
		Bands  []struct {
			ID    string `json:"id"`
			Label string `json:"label"`
		} `json:"bands"`
	}](t, respTbl)

	if outFromTbl.Source != "table" || len(outFromTbl.Bands) != 1 || outFromTbl.Bands[0].ID != "band-tbl" {
		t.Fatalf("expected table bands: %+v", outFromTbl)
	}
}

func TestM5_F15_MultipartUploads(t *testing.T) {
	h := startHotel(t, nil)

	// Helper for multipart request
	multipartUpload := func(method, path, csv string, want int) *httptest.ResponseRecorder {
		var body bytes.Buffer
		writer := multipart.NewWriter(&body)
		part, err := writer.CreatePart(textproto.MIMEHeader{
			"Content-Disposition": {`form-data; name="file"; filename="data.csv"`},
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
		req := httptest.NewRequestWithContext(t.Context(), method, path, &body)
		req.Header.Set("Authorization", "Bearer a")
		req.Header.Set("Content-Type", writer.FormDataContentType())
		return h.send(req, want)
	}

	// 1. Row 77: POST effective-template preview (readonly)
	const tmplCSV = "rate_code,currency,base_cents\nSTD,EUR,12000\nDLX,USD,18000\n"
	resp77 := multipartUpload(http.MethodPost, "/api/v3/brands/a/plans/effective-template", tmplCSV, http.StatusOK)
	previewOut := decode[struct {
		Preview struct {
			ValidRows  int      `json:"validRows"`
			RateCodes  []string `json:"rateCodes"`
			Currencies []string `json:"currencies"`
		} `json:"preview"`
	}](t, resp77)

	if previewOut.Preview.ValidRows != 2 || len(previewOut.Preview.RateCodes) != 2 || len(previewOut.Preview.Currencies) != 2 {
		t.Fatalf("unexpected template preview: %+v", previewOut)
	}

	// Row 77 invalid CSV format -> 400
	multipartUpload(http.MethodPost, "/api/v3/brands/a/plans/effective-template", "invalid,header\n1,2\n", http.StatusBadRequest)

	// 2. Row 222: PATCH channel-weights with audit
	const patchWeightsCSV = "channel_code,weight_bps\nDIRECT,6000\nOTA,4000\n"
	resp222 := multipartUpload(http.MethodPatch, "/api/v1/brands/a/channel-weights", patchWeightsCSV, http.StatusOK)
	patchOut := decode[struct {
		Updated int `json:"updated"`
	}](t, resp222)
	if patchOut.Updated != 2 {
		t.Fatalf("expected 2 updated weights, got %d", patchOut.Updated)
	}
	h.check(`SELECT count(*)=2 FROM public.channel_weights WHERE tenant='a'`)
	h.check(`SELECT count(*)=1 FROM public.outbox_messages WHERE topic='audit' AND body->>'action'='channel-weights.updated'`)

	// 3. Row 223: POST test-arm-binding with audit
	h.seed(`INSERT INTO public.trials (tenant, id, name, status, updated_at) VALUES ('a', 'tr-bind', 'Binding Trial', 'active', now())`)
	const bindCSV = "id,trial_id,arm_code,room_code\nbind-1,tr-bind,ARM_A,RM_101\nbind-2,tr-bind,ARM_B,RM_102\n"
	resp223 := multipartUpload(http.MethodPost, "/api/v1/brands/a/test-arm-binding", bindCSV, http.StatusCreated)
	bindOut := decode[struct {
		Imported int `json:"imported"`
	}](t, resp223)
	if bindOut.Imported != 2 {
		t.Fatalf("expected 2 imported bindings, got %d", bindOut.Imported)
	}
	h.check(`SELECT count(*)=2 FROM public.test_arm_bindings WHERE tenant='a'`)
	h.check(`SELECT count(*)=1 FROM public.outbox_messages WHERE topic='audit' AND body->>'action'='test-arm-bindings.imported'`)
}

func TestM5_F21_HMACPartnerPortal(t *testing.T) {
	h := startHotel(t, nil)

	// Helper for signing partner requests
	signedPortalReq := func(method, path, body, partner, secret string) *http.Request {
		t.Helper()
		req := httptest.NewRequestWithContext(t.Context(), method, path, strings.NewReader(body))
		if body != "" {
			req.Header.Set("Content-Type", "application/json")
		}
		if secret == "" {
			return req
		}
		digest, err := httpsign.GenerateContentDigestHeader(&req.Body, []string{"sha-256"})
		if err != nil {
			t.Fatal(err)
		}
		req.Header.Set("Content-Digest", digest)
		headers := []string{"@method", "@path", "@query", "content-digest"}
		signer, err := httpsign.NewHMACSHA256Signer([]byte(secret), httpsign.NewSignConfig().SetKeyID(partner).SetNonce(rand.Text()), httpsign.Headers(headers...))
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

	// Seed room pool and pledge
	h.seed(`INSERT INTO public.trials (tenant, id, name, status, updated_at) VALUES ('a', 'tr-p', 'Portal Trial', 'active', now())`)
	h.seed(`INSERT INTO public.trial_room_pools (tenant, id, trial_id, name, active, updated_at) VALUES ('a', 'pool-1', 'tr-p', 'Pool One', true, now())`)
	h.seed(`INSERT INTO public.control_plan_pledges (tenant, id, room_pool_id, partner_id, status, rooms_count, updated_at) VALUES
		('a', 'pledge-1', 'pool-1', 'portal', 'pending', 10, now())`)

	const partner = "portal"

	badKey := strings.Repeat("x", 32)
	// 1. Row 228: GET forecasts
	const path228 = "/api/portal/brands/a/room-pools/pool-1/control-plan/forecasts"
	// Unsigned -> 401
	h.send(signedPortalReq(http.MethodGet, path228, "", partner, ""), http.StatusUnauthorized)
	// Invalid signature -> 401
	h.send(signedPortalReq(http.MethodGet, path228, "", partner, badKey), http.StatusUnauthorized)
	// Valid HMAC -> 200
	resp228 := h.send(signedPortalReq(http.MethodGet, path228, "", partner, h.partnerKey), http.StatusOK)
	out228 := decode[struct {
		RoomPoolID string `json:"roomPoolId"`
		Forecasts  []struct {
			PledgeID   string `json:"pledgeId"`
			RoomsCount int32  `json:"roomsCount"`
			Status     string `json:"status"`
		} `json:"forecasts"`
	}](t, resp228)
	if out228.RoomPoolID != "pool-1" || len(out228.Forecasts) != 1 || out228.Forecasts[0].PledgeID != "pledge-1" {
		t.Fatalf("unexpected forecasts: %+v", out228)
	}

	// 2. Row 230: POST confirm pledge with audit
	const path230 = "/api/portal/v1/brands/a/room-pools/control-plan/pledges/pledge-1/confirm"
	// Unsigned -> 401
	h.send(signedPortalReq(http.MethodPost, path230, "{}", partner, ""), http.StatusUnauthorized)
	// Invalid secret -> 401
	h.send(signedPortalReq(http.MethodPost, path230, "{}", partner, badKey), http.StatusUnauthorized)
	// Valid HMAC -> 200
	resp230 := h.send(signedPortalReq(http.MethodPost, path230, "{}", partner, h.partnerKey), http.StatusOK)
	out230 := decode[struct {
		ID     string `json:"id"`
		Status string `json:"status"`
	}](t, resp230)
	if out230.ID != "pledge-1" || out230.Status != "confirmed" {
		t.Fatalf("unexpected confirm output: %+v", out230)
	}
	h.check(`SELECT status='confirmed' FROM public.control_plan_pledges WHERE id='pledge-1'`)
	h.check(`SELECT count(*)=1 FROM public.outbox_messages WHERE topic='audit' AND body->>'action'='control-plan-pledges.confirmed'`)

	// 3. Row 231: POST pledges imports validation (readonly)
	const path231 = "/api/portal/v1/brands/a/room-pools/control-plan/pledges/imports"
	const body231 = `{"pledges":[{"roomPoolId":"pool-1","roomsCount":7},{"roomPoolId":"pool-1","roomsCount":3}]}`
	// Unsigned -> 401
	h.send(signedPortalReq(http.MethodPost, path231, body231, partner, ""), http.StatusUnauthorized)
	// Valid HMAC -> 200
	resp231 := h.send(signedPortalReq(http.MethodPost, path231, body231, partner, h.partnerKey), http.StatusOK)
	out231 := decode[struct {
		ValidCount int   `json:"validCount"`
		TotalRooms int32 `json:"totalRooms"`
	}](t, resp231)
	if out231.ValidCount != 2 || out231.TotalRooms != 10 {
		t.Fatalf("unexpected imports validation: %+v", out231)
	}
}
