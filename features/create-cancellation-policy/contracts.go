// Package createcancellationpolicy implements create cancellation policy.
package createcancellationpolicy

import (
	"context"

	"example.com/hotel-twin/lib/policy"
	"example.com/hotel-twin/store/tables"
	"github.com/everything-dies/mechanization-takes-command/factory"
	"github.com/everything-dies/mechanization-takes-command/platform"
)

type Input struct{ policy.Terms }
type Output = policy.Item

func Validate(input Input) error                   { return input.Validate() }
func Authorize(_ platform.Identity, _ Input) error { return nil }

func Steps(ctx context.Context, env factory.Env, input Input) (Output, error) {
	row := tables.CancellationPolicy{ID: env.NewID(), Active: true}
	input.Set(env, &row)
	stored, err := tables.CancellationPolicies.Put(ctx, env.Tx, row, platform.Absent)
	return policy.Show(stored), err
}

func Audit(_ Input, output Output) factory.Change {
	return factory.Change{Subject: "cancellation_policies/" + output.ID}
}
