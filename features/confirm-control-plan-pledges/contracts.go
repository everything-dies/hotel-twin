// Package confirmcontrolplanpledges confirms control plan pledges for partner.
package confirmcontrolplanpledges

import (
	"context"
	"strings"

	"example.com/hotel-twin/store/tables"
	"github.com/everything-dies/mechanization-takes-command/factory"
	"github.com/everything-dies/mechanization-takes-command/platform"
)

type Input struct {
	PledgeID string `json:"-" path:"p"`
}

type Output struct {
	ID     string `json:"id"`
	Status string `json:"status"`
}

func Validate(input Input) error {
	if strings.TrimSpace(input.PledgeID) == "" {
		return platform.FieldError{Field: "p", Message: "pledge ID is required"}
	}
	return nil
}

func Authorize(caller platform.Identity, _ Input) error {
	if caller.Partner == "" {
		return factory.Forbidden("partner identity is required")
	}
	return nil
}

func Steps(ctx context.Context, env factory.Env, input Input) (Output, error) {
	pledge, err := tables.ControlPlanPledges.Get(ctx, env.Tx, input.PledgeID)
	if err != nil {
		return Output{}, err
	}
	now := env.Clock.Now()
	pledge.Status = "confirmed"
	pledge.UpdatedAt.Time, pledge.UpdatedAt.Valid = now, true
	_, err = tables.ControlPlanPledges.Put(ctx, env.Tx, pledge, pledge.Version)
	if err != nil {
		return Output{}, err
	}
	return Output{ID: pledge.ID, Status: "confirmed"}, nil
}

func Audit(_ Input, output Output) factory.Change {
	return factory.Change{Subject: "control_plan_pledges", Detail: map[string]any{"id": output.ID}}
}
