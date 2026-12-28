// Package createplan implements create plan.
package createplan

import (
	"context"
	"strings"

	"example.com/hotel-twin/app"
	"example.com/hotel-twin/lib/plan"
	"example.com/hotel-twin/store/tables"
	"github.com/everything-dies/mechanization-takes-command/factory"
	"github.com/everything-dies/mechanization-takes-command/platform"
)

type RateCode = plan.RateCode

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
	return plan.ValidateRates(input.RateCodes)
}

func Authorize(platform.Identity, Input) error { return nil }
func Same(input Input) any                     { return input }

func Begin(caller platform.Identity, input Input) State {
	return State{Tenant: caller.Tenant, Request: input}
}

func StepSyncPlan(ctx context.Context, services app.Services, key string, state *State) error {
	hash, err := plan.Hash(state.Request.RateCodes)
	if err != nil {
		return err
	}
	state.RateCodeHash = hash
	state.ExternalID, err = plan.Sync(ctx, services, key, state.Tenant, state.Request.Status, hash)
	return err
}

func UndoSyncPlan(ctx context.Context, services app.Services, key string, _ State) error {
	return plan.Undo(ctx, services, key)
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
	if err := plan.InsertRates(ctx, env, row, state.Request.RateCodes); err != nil {
		return Output{}, err
	}
	return Output{ID: id, Status: row.Status}, nil
}

func Audit(_ State, output Output) factory.Change {
	return factory.Change{Subject: "plans/" + output.ID}
}

// Transient returns false because the client already retries keyed writes.
func Transient(error) bool { return false }
