// Package planmealpackages lists meal package runs and status for a plan.
package planmealpackages

import (
	"context"
	"encoding/json"
	"strings"

	"example.com/hotel-twin/store/tables"
	"github.com/everything-dies/mechanization-takes-command/factory"
	"github.com/everything-dies/mechanization-takes-command/platform"
)

type Input struct {
	PlanID string `json:"-" path:"planId"`
}

type Run struct {
	ID            string          `json:"id"`
	PlanID        string          `json:"planId"`
	Status        string          `json:"status"`
	Enrolled      bool            `json:"enrolled"`
	ResultPayload json.RawMessage `json:"resultPayload,omitempty"`
	Guarded       bool            `json:"guarded"`
}

type Output struct {
	Runs      []Run `json:"runs"`
	Truncated bool  `json:"truncated"`
}

func Validate(input Input) error {
	if strings.TrimSpace(input.PlanID) == "" {
		return platform.FieldError{Field: "planId", Message: "is required"}
	}
	return nil
}

func Authorize(platform.Identity, Input) error { return nil }

func Steps(ctx context.Context, env factory.Env, input Input) (Output, error) {
	if _, err := tables.Plans.Get(ctx, env.Tx, input.PlanID); err != nil {
		return Output{}, err
	}
	guarded, err := env.Flows().IsGuarded(ctx, "plans", input.PlanID)
	if err != nil {
		return Output{}, err
	}
	c := tables.MealPackageRuns.C
	rows, err := tables.MealPackageRuns.Find(ctx, env.Tx, c.PlanID.Is(input.PlanID), c.ID.Up())
	if err != nil {
		return Output{}, err
	}
	truncated := len(rows) > 200
	if truncated {
		rows = rows[:200]
	}
	runs := make([]Run, len(rows))
	for i, r := range rows {
		runs[i] = Run{
			ID:            r.ID,
			PlanID:        r.PlanID,
			Status:        r.Status,
			Enrolled:      r.Enrolled,
			ResultPayload: r.ResultPayload,
			Guarded:       guarded,
		}
	}
	return Output{Runs: runs, Truncated: truncated}, nil
}
