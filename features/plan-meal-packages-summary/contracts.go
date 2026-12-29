// Package planmealpackagessummary reports whether flow meal-packages holds a plan row.
package planmealpackagessummary

import (
	"context"
	"strings"

	"example.com/hotel-twin/store/tables"
	"github.com/everything-dies/mechanization-takes-command/factory"
	"github.com/everything-dies/mechanization-takes-command/platform"
)

type Input struct {
	PlanID string `json:"-" path:"planId"`
}

type Output struct {
	PlanID  string `json:"planId"`
	Guarded bool   `json:"guarded"`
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
	return Output{PlanID: input.PlanID, Guarded: guarded}, nil
}
