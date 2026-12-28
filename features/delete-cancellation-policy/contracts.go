// Package deletecancellationpolicy implements delete cancellation policy.
package deletecancellationpolicy

import (
	"context"

	"example.com/hotel-twin/lib/policy"
	"example.com/hotel-twin/store/tables"
	"github.com/everything-dies/mechanization-takes-command/factory"
	"github.com/everything-dies/mechanization-takes-command/platform"
)

type Input struct{}
type Resource = tables.CancellationPolicy
type Output struct {
	ID string `json:"id"`
}

func Validate(_ Input) error                                   { return nil }
func Authorize(_ platform.Identity, _ Resource, _ Input) error { return nil }

func Steps(ctx context.Context, env factory.Env, row Resource, _ Input) (Output, error) {
	if !row.Active {
		return Output{}, platform.ErrNotFound
	}
	if err := policy.CheckUnused(ctx, env.Tx, row.ID); err != nil {
		return Output{}, err
	}
	row.Active = false
	row.UpdatedAt.Time = env.Clock.Now()
	_, err := tables.CancellationPolicies.Put(ctx, env.Tx, row, row.Version)
	return Output{ID: row.ID}, err
}

func Audit(_ Input, output Output) factory.Change {
	return factory.Change{Subject: "cancellation_policies/" + output.ID}
}
