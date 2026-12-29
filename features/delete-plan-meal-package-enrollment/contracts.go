// Package deleteplanmealpackageenrollment implements undo meal package enrollment.
package deleteplanmealpackageenrollment

import (
	"context"
	"strings"

	"example.com/hotel-twin/lib/plan"
	"example.com/hotel-twin/store/tables"
	"github.com/everything-dies/mechanization-takes-command/factory"
	"github.com/everything-dies/mechanization-takes-command/platform"
)

type Input struct {
	PlanID string `json:"-" path:"planId"`
	RunID  string `json:"-" path:"runId"`
}

type Output struct {
	ID string `json:"id"`
}

func Validate(input Input) error {
	if strings.TrimSpace(input.PlanID) == "" {
		return platform.FieldError{Field: "planId", Message: "is required"}
	}
	if strings.TrimSpace(input.RunID) == "" {
		return platform.FieldError{Field: "runId", Message: "is required"}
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
	if guarded {
		return Output{}, factory.Conflict("a meal package run is currently open for this plan")
	}
	run, err := tables.MealPackageRuns.Get(ctx, env.Tx, input.RunID)
	if err != nil || run.PlanID != input.PlanID {
		return Output{}, platform.ErrNotFound
	}
	run.Enrolled = false
	run.UpdatedAt.Time, run.UpdatedAt.Valid = env.Clock.Now(), true
	if _, err := tables.MealPackageRuns.Put(ctx, env.Tx, run, run.Version); err != nil {
		return Output{}, err
	}
	if err := plan.TouchPlan(ctx, env, input.PlanID); err != nil {
		return Output{}, err
	}
	return Output{ID: run.ID}, nil
}

func Audit(input Input, output Output) factory.Change {
	return factory.Change{Subject: "meal_package_runs/" + output.ID, Detail: map[string]any{"planId": input.PlanID}}
}
