// Package eligibleguests implements portal eligible guests check.
package eligibleguests

import (
	"context"

	"github.com/everything-dies/mechanization-takes-command/factory"
	"github.com/everything-dies/mechanization-takes-command/platform"
)

type Input struct{}
type Output struct {
	Eligible bool `json:"eligible"`
}

func Validate(_ Input) error                       { return nil }
func Authorize(_ platform.Identity, _ Input) error { return nil }

func Steps(_ context.Context, _ factory.Env, _ Input) (Output, error) {
	return Output{Eligible: true}, nil
}
