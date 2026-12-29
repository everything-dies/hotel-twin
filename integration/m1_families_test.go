package integration

import (
	"net/http"
	"testing"

	"github.com/everything-dies/mechanization-takes-command/platform"
	"github.com/everything-dies/mechanization-takes-command/platform/fake"
)

func TestM1_F01_StaticAndTokenReads(t *testing.T) {
	h := startHotel(t, nil)

	// Row 42: Currencies (reads caller grants)
	resp := h.request("a", http.MethodGet, "/api/v1/brands/a/currencies", "", "", http.StatusOK)
	currencies := decode[struct {
		Tenants []string `json:"tenants"`
	}](t, resp)
	if len(currencies.Tenants) == 0 || currencies.Tenants[0] != "a" {
		t.Fatalf("currencies: got %v, want ['a']", currencies.Tenants)
	}

	// Row 43: Currencies options
	resp = h.request("a", http.MethodGet, "/api/v1/brands/a/currencies/options", "", "", http.StatusOK)
	options := decode[struct {
		Options []string `json:"options"`
	}](t, resp)
	if len(options.Options) == 0 {
		t.Fatalf("currency options: got empty list")
	}

	// Row 37: Forecasts history
	resp = h.request("a", http.MethodGet, "/api/v1/brands/a/forecasts/history", "", "", http.StatusOK)
	history := decode[struct {
		History []string `json:"history"`
	}](t, resp)
	if history.History == nil {
		t.Fatalf("forecasts history: got nil")
	}

	// Row 45: Guest segments schema
	resp = h.request("a", http.MethodGet, "/api/v1/brands/a/guest-segments/schema", "", "", http.StatusOK)
	schema := decode[struct {
		Version string   `json:"version"`
		Fields  []string `json:"fields"`
	}](t, resp)
	if schema.Version == "" || len(schema.Fields) == 0 {
		t.Fatalf("guest segments schema: got %+v", schema)
	}

	// Row 58: Eligible guests (portal check)
	resp = h.request("a", http.MethodPost, "/api/portal/v1/brands/a/eligible-guests", "{}", "", http.StatusOK)
	eligible := decode[struct {
		Eligible bool `json:"eligible"`
	}](t, resp)
	if !eligible.Eligible {
		t.Fatalf("eligible guests: got false, want true")
	}

	// Row 8: Room class upgrades import runs
	resp = h.request("a", http.MethodGet, "/api/v2/brands/a/room-class-upgrades/imports/runs", "", "", http.StatusOK)
	runs := decode[struct {
		Runs []string `json:"runs"`
	}](t, resp)
	if runs.Runs == nil {
		t.Fatalf("import runs: got nil")
	}

	// Row 210: Trials history
	resp = h.request("a", http.MethodGet, "/api/v1/brands/a/trials/history", "", "", http.StatusOK)
	trials := decode[struct {
		History []string `json:"history"`
	}](t, resp)
	if trials.History == nil {
		t.Fatalf("trials history: got nil")
	}
}

func TestM1_F02_PagedLists_SharedAndTenantIsolation(t *testing.T) {
	h := startHotel(t, nil)

	// Seed shared tables: markets & resort_amenities
	h.seed(`INSERT INTO public.markets (id, code, name, currency, updated_at)
		VALUES ('mkt-eur', 'EUR-MKT', 'Europe Market', 'EUR', now())
		ON CONFLICT (id) DO NOTHING`)
	h.seed(`INSERT INTO public.resort_amenities (id, code, name, category, updated_at)
		VALUES ('amen-pool', 'POOL', 'Swimming Pool', 'outdoor', now())
		ON CONFLICT (id) DO NOTHING`)

	// Shared table visible across tenants
	respA := h.request("a", http.MethodGet, "/api/v1/brands/a/markets", "", "", http.StatusOK)
	marketsA := decode[struct {
		Items []struct {
			Code string `json:"code"`
			Name string `json:"name"`
		} `json:"items"`
	}](t, respA)
	if len(marketsA.Items) == 0 || marketsA.Items[0].Code != "EUR-MKT" {
		t.Fatalf("markets for tenant a: got %+v", marketsA)
	}

	respB := h.request("b", http.MethodGet, "/api/v1/brands/b/markets", "", "", http.StatusOK)
	marketsB := decode[struct {
		Items []struct {
			Code string `json:"code"`
			Name string `json:"name"`
		} `json:"items"`
	}](t, respB)
	if len(marketsB.Items) == 0 || marketsB.Items[0].Code != "EUR-MKT" {
		t.Fatalf("markets for tenant b (shared): got %+v", marketsB)
	}

	// Resort amenities shared table
	respAmen := h.request("a", http.MethodGet, "/api/v1/brands/a/resort-amenities", "", "", http.StatusOK)
	amenities := decode[struct {
		Items []struct {
			Code string `json:"code"`
			Name string `json:"name"`
		} `json:"items"`
	}](t, respAmen)
	if len(amenities.Items) == 0 || amenities.Items[0].Code != "POOL" {
		t.Fatalf("resort amenities: got %+v", amenities)
	}

	// Seed tenant-isolated table: eligible_loyalty_guests
	h.seed(`INSERT INTO public.eligible_loyalty_guests (tenant, id, guest_code, tier_code, active, updated_at)
		VALUES ('a', 'elg-a', 'GUEST-TENANT-A', 'GOLD', true, now()),
		       ('b', 'elg-b', 'GUEST-TENANT-B', 'PLATINUM', true, now())
		ON CONFLICT (tenant, id) DO NOTHING`)

	// Tenant A must only see GUEST-TENANT-A
	respGuestsA := h.request("a", http.MethodGet, "/api/v1/brands/a/eligible-loyalty/guests", "", "", http.StatusOK)
	guestsA := decode[struct {
		Items []struct {
			GuestCode string `json:"guestCode"`
		} `json:"items"`
	}](t, respGuestsA)
	if len(guestsA.Items) != 1 || guestsA.Items[0].GuestCode != "GUEST-TENANT-A" {
		t.Fatalf("tenant A guests: got %+v, want only GUEST-TENANT-A", guestsA)
	}

	// Tenant B must only see GUEST-TENANT-B
	respGuestsB := h.request("b", http.MethodGet, "/api/v1/brands/b/eligible-loyalty/guests", "", "", http.StatusOK)
	guestsB := decode[struct {
		Items []struct {
			GuestCode string `json:"guestCode"`
		} `json:"items"`
	}](t, respGuestsB)
	if len(guestsB.Items) != 1 || guestsB.Items[0].GuestCode != "GUEST-TENANT-B" {
		t.Fatalf("tenant B guests: got %+v, want only GUEST-TENANT-B", guestsB)
	}

	// Cleaning board rules (tenant isolated)
	h.seed(`INSERT INTO public.cleaning_board_rules (tenant, id, name, fee_cents, active, updated_at)
		VALUES ('a', 'cbr-1', 'Standard Clean', 3000, true, now())
		ON CONFLICT (tenant, id) DO NOTHING`)
	respRules := h.request("a", http.MethodGet, "/api/v1/brands/a/cleaning-board-rules", "", "", http.StatusOK)
	rules := decode[struct {
		Items []struct {
			Name     string `json:"name"`
			FeeCents int64  `json:"feeCents"`
		} `json:"items"`
	}](t, respRules)
	if len(rules.Items) == 0 || rules.Items[0].Name != "Standard Clean" {
		t.Fatalf("cleaning board rules: got %+v", rules)
	}
}

func TestM1_F08_Ask_OutsideServiceForwarding(t *testing.T) {
	outsideHandler := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/room-class-upgrades/rebuild-ranks":
			w.WriteHeader(http.StatusNoContent)
		case "/weekend-package-cost":
			platform.WriteJSON(w, http.StatusOK, map[string]any{
				"amountCents": 18500,
				"currency":    "EUR",
			})
		case "/meal-packages/preview":
			platform.WriteJSON(w, http.StatusOK, map[string]any{
				"status": "completed",
			})
		default:
			http.NotFound(w, r)
		}
	})

	h := startHotel(t, outsideHandler)

	// Row 1: Rebuild upgrade ranks (permission: write)
	h.request("a", http.MethodPost, "/api/v1/brands/a/room-class-upgrades/rebuild-ranks", `{"payload":{}}`, "", http.StatusOK)

	// Row 18: Weekend package cost
	resp := h.request("a", http.MethodPost, "/api/v1/brands/a/quote-engine/weekend-package-cost", `{"payload":{"nights":2}}`, "", http.StatusOK)
	quote := decode[struct {
		AmountCents int64  `json:"amountCents"`
		Currency    string `json:"currency"`
	}](t, resp)
	if quote.AmountCents != 18500 || quote.Currency != "EUR" {
		t.Fatalf("weekend package cost: got %+v, want 18500 EUR", quote)
	}

	// Row 80: Preview meal packages
	respMeal := h.request("a", http.MethodGet, "/api/v3/brands/a/plans/meal-packages/preview?planId=plan-1", "", "", http.StatusOK)
	mealResult := decode[struct {
		Status string `json:"status"`
	}](t, respMeal)
	if mealResult.Status != "completed" {
		t.Fatalf("preview meal packages: got %+v, want completed", mealResult)
	}
}

func TestM1_F22_TestAndSandboxRoutes(t *testing.T) {
	h := startHotel(t, nil, func(deps *platform.Dependencies) {
		deps.Environment = platform.EnvTest
		if tokens, ok := deps.Tokens.(fake.Tokens); ok {
			tokens["sandbox-admin"] = platform.Identity{
				UserID: "admin-user",
				Roles:  []string{"sandbox-admin"},
			}
		}
	})

	// Row 44: Seed sample inventory (tenant from token)
	respSeed := h.request("a", http.MethodPost, "/api/v1/fixtures/sample-hotels/seed-inventory", `{"periodKey":"2026-Q1","roomClassCode":"STD","roomsCount":20}`, "", http.StatusOK)
	seed := decode[struct {
		ID string `json:"id"`
	}](t, respSeed)
	if seed.ID == "" {
		t.Fatalf("seed inventory: missing ID")
	}

	// Row 53: Create stay rehearsal
	respRehearsal := h.request("a", http.MethodPost, "/api/v1/sandbox/stay-rehearsals", `{"label":"Summer Rehearsal","checkIn":"2026-07-01","nights":3}`, "", http.StatusOK)
	rehearsal := decode[struct {
		ID string `json:"id"`
	}](t, respRehearsal)
	if rehearsal.ID == "" {
		t.Fatalf("create stay rehearsal: missing ID")
	}

	// Row 54: Delete stay rehearsal
	respDelRehearsal := h.request("a", http.MethodDelete, "/api/v1/sandbox/stay-rehearsals/"+rehearsal.ID, "", "", http.StatusOK)
	delRehearsal := decode[struct {
		Deleted bool `json:"deleted"`
	}](t, respDelRehearsal)
	if !delRehearsal.Deleted {
		t.Fatalf("delete stay rehearsal: got false, want true")
	}

	// Row 217: Create sandbox room
	respRoom := h.request("a", http.MethodPost, "/api/v1/sandbox/room", `{"roomCode":"RM-301","roomClass":"SUITE"}`, "", http.StatusOK)
	room := decode[struct {
		ID string `json:"id"`
	}](t, respRoom)
	if room.ID == "" {
		t.Fatalf("create sandbox room: missing ID")
	}

	// Row 216: Show sandbox room
	respShowRoom := h.request("a", http.MethodGet, "/api/v1/sandbox/room", "", "", http.StatusOK)
	showRoom := decode[struct {
		Rooms []struct {
			RoomCode  string `json:"roomCode"`
			RoomClass string `json:"roomClass"`
		} `json:"rooms"`
	}](t, respShowRoom)
	foundRoom := false
	for _, r := range showRoom.Rooms {
		if r.RoomCode == "RM-301" {
			foundRoom = true
			break
		}
	}
	if !foundRoom {
		t.Fatalf("show sandbox room: RM-301 not found in %+v", showRoom)
	}

	// Row 218: Delete sandbox room
	respDelRoom := h.request("a", http.MethodDelete, "/api/v1/sandbox/room?roomCode=RM-301", "", "", http.StatusOK)
	delRoom := decode[struct {
		Deleted bool `json:"deleted"`
	}](t, respDelRoom)
	if !delRoom.Deleted {
		t.Fatalf("delete sandbox room: got false, want true")
	}

	// Rows 235-237: Sandbox seasons (tenant.from: "none", roles: ["sandbox-admin"])
	respSeason := h.request("sandbox-admin", http.MethodPost, "/api/v1/sandbox/seasons", `{"code":"WINTER-26","name":"Winter 2026","active":true}`, "", http.StatusOK)
	season := decode[struct {
		ID string `json:"id"`
	}](t, respSeason)
	if season.ID == "" {
		t.Fatalf("create sandbox season: missing ID")
	}

	// List seasons
	respListSeasons := h.request("sandbox-admin", http.MethodGet, "/api/v1/sandbox/seasons", "", "", http.StatusOK)
	listSeasons := decode[struct {
		Seasons []struct {
			Code string `json:"code"`
			Name string `json:"name"`
		} `json:"seasons"`
	}](t, respListSeasons)
	foundSeason := false
	for _, s := range listSeasons.Seasons {
		if s.Code == "WINTER-26" {
			foundSeason = true
			break
		}
	}
	if !foundSeason {
		t.Fatalf("list seasons: WINTER-26 not found in %+v", listSeasons)
	}

	// Delete season
	respDelSeason := h.request("sandbox-admin", http.MethodDelete, "/api/v1/sandbox/seasons?code=WINTER-26", "", "", http.StatusOK)
	delSeason := decode[struct {
		Deleted bool `json:"deleted"`
	}](t, respDelSeason)
	if !delSeason.Deleted {
		t.Fatalf("delete sandbox season: got false, want true")
	}
}
