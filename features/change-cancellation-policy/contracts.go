// Package changecancellationpolicy implements change cancellation policy.
package changecancellationpolicy

import (
	"context"

	"example.com/hotel-twin/lib/policy"
	"example.com/hotel-twin/store/tables"
	"github.com/everything-dies/mechanization-takes-command/factory"
	"github.com/everything-dies/mechanization-takes-command/platform"
)

type Input struct{ policy.Terms }
type Resource = tables.CancellationPolicy
type Output = policy.Item

func Validate(input Input) error                               { return input.Validate() }
func Authorize(_ platform.Identity, _ Resource, _ Input) error { return nil }

func Apply(ctx context.Context, env factory.Env, row Resource, input Input) (Resource, Output, error) {
	if !row.Active {
		return row, Output{}, platform.ErrNotFound
	}
	if err := policy.CheckUnused(ctx, env.Tx, row.ID); err != nil {
		return row, Output{}, err
	}
	input.Set(env, &row)
	return row, policy.Show(row), nil
}
