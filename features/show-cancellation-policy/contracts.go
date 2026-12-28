// Package showcancellationpolicy implements show cancellation policy.
package showcancellationpolicy

import (
	"context"

	"example.com/hotel-twin/lib/policy"
	"example.com/hotel-twin/store/tables"
	"github.com/everything-dies/mechanization-takes-command/factory"
	"github.com/everything-dies/mechanization-takes-command/platform"
)

type Input struct{}
type Resource = tables.CancellationPolicy
type Output = policy.Item

func Validate(_ Input) error                                   { return nil }
func Authorize(_ platform.Identity, _ Resource, _ Input) error { return nil }

func Steps(_ context.Context, _ factory.Env, row Resource, _ Input) (Output, error) {
	if !row.Active {
		return Output{}, platform.ErrNotFound
	}
	return policy.Show(row), nil
}
