// Package currencies implements currencies inspection from caller grants.
package currencies

import (
	"context"
	"slices"

	"github.com/everything-dies/mechanization-takes-command/factory"
	"github.com/everything-dies/mechanization-takes-command/platform"
)

type Input struct{}
type Output struct {
	Tenants []string `json:"tenants"`
}

func Validate(_ Input) error                       { return nil }
func Authorize(_ platform.Identity, _ Input) error { return nil }

func Steps(_ context.Context, env factory.Env, _ Input) (Output, error) {
	tenants := make([]string, 0, len(env.Caller.Grants))
	for t := range env.Caller.Grants {
		tenants = append(tenants, t)
	}
	slices.Sort(tenants)
	return Output{Tenants: tenants}, nil
}
