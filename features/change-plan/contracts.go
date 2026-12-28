// Package changeplan synchronizes only transitions from the stored plan status.
package changeplan

import (
	"context"
	"strings"

	"example.com/hotel-twin/app"
	"example.com/hotel-twin/lib/plan"
	"example.com/hotel-twin/store/tables"
	"github.com/everything-dies/mechanization-takes-command/factory"
	"github.com/everything-dies/mechanization-takes-command/platform"
)

type Input struct {
	ID        string          `path:"p" json:"-"`
	Name      string          `json:"name,omitempty"`
	Status    string          `json:"status"`
	RateCodes []plan.RateCode `json:"rateCodes,omitempty"`
}

type State struct {
	Plan       tables.Plan     `json:"plan"`
	Status     string          `json:"status"`
	RateCodes  []plan.RateCode `json:"rateCodes,omitempty"`
	ExternalID string          `json:"externalId,omitempty"`
}

type Output struct {
	ID     string `json:"id"`
	Status string `json:"status"`
}

func Validate(input Input) error {
	if strings.TrimSpace(input.Status) == "" {
		return platform.FieldError{Field: "status", Message: "is required"}
	}
	if input.Name != "" && strings.TrimSpace(input.Name) == "" {
		return platform.FieldError{Field: "name", Message: "must not be blank"}
	}
	if input.RateCodes != nil {
		return plan.ValidateRates(input.RateCodes)
	}
	return nil
}

func Authorize(platform.Identity, Input) error { return nil }
func Same(input Input) any                     { return []any{input.ID, input} }

func Begin(ctx context.Context, env factory.Env, input Input) (State, error) {
	row, err := tables.Plans.Get(ctx, env.Tx, input.ID)
	if err != nil {
		return State{}, err
	}
	if input.Name != "" {
		row.Name = input.Name
	}
	if input.RateCodes != nil {
		row.RateCodeHash, err = plan.Hash(input.RateCodes)
		if err != nil {
			return State{}, err
		}
	}
	return State{Plan: row, Status: input.Status, RateCodes: input.RateCodes}, nil
}

func StepSyncPlan(ctx context.Context, services app.Services, key string, state *State) error {
	if state.Plan.Status == state.Status {
		return nil
	}
	id, err := plan.Sync(ctx, services, key, state.Plan.Tenant, state.Status, state.Plan.RateCodeHash)
	state.ExternalID = id
	return err
}

func UndoSyncPlan(ctx context.Context, services app.Services, key string, state State) error {
	if state.Plan.Status == state.Status {
		return nil
	}
	return plan.Undo(ctx, services, key)
}

func Finish(ctx context.Context, env factory.Env, _ string, state State) (Output, error) {
	row := state.Plan
	if row.Status != state.Status {
		if strings.TrimSpace(state.ExternalID) == "" {
			return Output{}, platform.ErrRejected
		}
		row.ExternalID.String, row.ExternalID.Valid = state.ExternalID, true
		row.Status = state.Status
	}
	row.UpdatedAt.Time = env.Clock.Now()
	if _, err := tables.Plans.Put(ctx, env.Tx, row, row.Version); err != nil {
		return Output{}, err
	}
	if state.RateCodes != nil {
		if err := tables.PlanRateCodes.DeleteWhere(ctx, env.Tx, tables.PlanRateCodes.C.PlanID.Is(row.ID)); err != nil {
			return Output{}, err
		}
		if err := plan.InsertRates(ctx, env, row, state.RateCodes); err != nil {
			return Output{}, err
		}
	}
	return Output{ID: row.ID, Status: row.Status}, nil
}

func Audit(_ State, output Output) factory.Change {
	return factory.Change{Subject: "plans/" + output.ID}
}

// Transient leaves retries to the keyed client.
func Transient(error) bool { return false }
