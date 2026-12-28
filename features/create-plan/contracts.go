// Package createplan implements create plan.
package createplan

import (
	"context"
	"crypto/sha256"
	"encoding/json"
	"fmt"
	"strings"

	"example.com/hotel-twin/app"
	syncplan "example.com/hotel-twin/services/plan-sync/client"
	"example.com/hotel-twin/store/tables"
	"github.com/everything-dies/mechanization-takes-command/factory"
	"github.com/everything-dies/mechanization-takes-command/platform"
)

type RateCode struct {
	Code      string `json:"code"`
	Currency  string `json:"currency"`
	BaseCents int64  `json:"baseCents"`
}

type Input struct {
	Name      string     `json:"name"`
	Status    string     `json:"status"`
	RateCodes []RateCode `json:"rateCodes"`
}

type State struct {
	Tenant       string `json:"tenant"`
	Request      Input  `json:"request"`
	RateCodeHash string `json:"rateCodeHash"`
	ExternalID   string `json:"externalId"`
}

type Output struct {
	ID     string `json:"id"`
	Status string `json:"status"`
}

func Validate(input Input) error {
	if strings.TrimSpace(input.Name) == "" {
		return platform.FieldError{Field: "name", Message: "is required"}
	}
	if strings.TrimSpace(input.Status) == "" {
		return platform.FieldError{Field: "status", Message: "is required"}
	}
	if len(input.RateCodes) == 0 {
		return platform.FieldError{Field: "rateCodes", Message: "is required"}
	}
	seen := make(map[string]bool, len(input.RateCodes))
	for _, rate := range input.RateCodes {
		if strings.TrimSpace(rate.Code) == "" || seen[rate.Code] || strings.TrimSpace(rate.Currency) == "" || rate.BaseCents < 0 {
			return platform.FieldError{Field: "rateCodes", Message: "requires distinct codes, currencies and nonnegative rates"}
		}
		seen[rate.Code] = true
	}
	return nil
}

func Authorize(platform.Identity, Input) error { return nil }
func Same(input Input) any                     { return input }

func Begin(caller platform.Identity, input Input) State {
	return State{Tenant: caller.Tenant, Request: input}
}

func StepSyncPlan(ctx context.Context, services app.Services, key string, state *State) error {
	if services.PlanSync == nil {
		return platform.ErrUnavailable
	}
	rates, err := json.Marshal(state.Request.RateCodes)
	if err != nil {
		return err
	}
	hash := sha256.Sum256(rates)
	state.RateCodeHash = string(fmt.Appendf(nil, "%x", hash))
	response, err := services.PlanSync.UpsertPlanState(ctx, &syncplan.UpsertPlanStateReq{
		Tenant: state.Tenant, Status: state.Request.Status, RateCodeHash: state.RateCodeHash,
	}, syncplan.UpsertPlanStateParams{ID: key, IdempotencyKey: key})
	if err != nil {
		return err
	}
	result, ok := response.(*syncplan.UpsertPlanStateOK)
	if !ok {
		return platform.ErrUnavailable
	}
	state.ExternalID = result.ExternalId
	return nil
}

func UndoSyncPlan(ctx context.Context, services app.Services, key string, _ State) error {
	if services.PlanSync == nil {
		return platform.ErrUnavailable
	}
	_, err := services.PlanSync.DeletePlanState(ctx, syncplan.DeletePlanStateParams{ID: key, IdempotencyKey: key})
	return err
}

func Finish(ctx context.Context, env factory.Env, id string, state State) (Output, error) {
	// A successful upsert with no usable ID still needs compensation.
	if strings.TrimSpace(state.ExternalID) == "" {
		return Output{}, platform.ErrRejected
	}
	row := tables.Plan{ID: id, Name: state.Request.Name, Status: state.Request.Status, RateCodeHash: state.RateCodeHash}
	row.ExternalID.String, row.ExternalID.Valid = state.ExternalID, true
	row.UpdatedAt.Time, row.UpdatedAt.Valid = env.Clock.Now(), true
	if _, err := tables.Plans.Put(ctx, env.Tx, row, platform.Absent); err != nil {
		return Output{}, err
	}
	for _, rate := range state.Request.RateCodes {
		child := tables.PlanRateCode{ID: env.NewID(), PlanID: id, Code: rate.Code, Currency: rate.Currency, BaseCents: rate.BaseCents, UpdatedAt: row.UpdatedAt}
		if _, err := tables.PlanRateCodes.Put(ctx, env.Tx, child, platform.Absent); err != nil {
			return Output{}, err
		}
	}
	return Output{ID: id, Status: row.Status}, nil
}

func Audit(_ State, output Output) factory.Change {
	return factory.Change{Subject: "plans/" + output.ID}
}

// Transient returns false because the client already retries keyed writes.
func Transient(error) bool { return false }
