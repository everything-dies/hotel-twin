// Package deleteplan implements delete plan.
package deleteplan

import (
	"context"

	"example.com/hotel-twin/store/tables"
	"github.com/everything-dies/mechanization-takes-command/factory"
	"github.com/everything-dies/mechanization-takes-command/platform"
)

type Input struct{}
type Resource = tables.Plan
type Output struct {
	ID string `json:"id"`
}

func Validate(_ Input) error                                   { return nil }
func Authorize(_ platform.Identity, _ Resource, _ Input) error { return nil }

func Steps(ctx context.Context, env factory.Env, row Resource, _ Input) (Output, error) {
	if row.Status == "active" {
		return Output{}, factory.Conflict("cannot delete an active plan")
	}
	guarded, err := env.Flows().IsGuarded(ctx, "plans", row.ID)
	if err != nil {
		return Output{}, err
	}
	if guarded {
		return Output{}, platform.ErrGuarded
	}
	if err := tables.Plans.Delete(ctx, env.Tx, row.ID); err != nil {
		return Output{}, err
	}
	return Output{ID: row.ID}, nil
}

func Audit(_ Input, output Output) factory.Change {
	return factory.Change{Subject: "plans/" + output.ID}
}
