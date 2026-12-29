// Package roomclassupgradeimportruns implements room class upgrade import runs.
package roomclassupgradeimportruns

import (
	"context"

	"github.com/everything-dies/mechanization-takes-command/factory"
	"github.com/everything-dies/mechanization-takes-command/platform"
)

type Input struct{}
type Output struct {
	Runs []string `json:"runs"`
}

func Validate(_ Input) error                       { return nil }
func Authorize(_ platform.Identity, _ Input) error { return nil }

func Steps(_ context.Context, _ factory.Env, _ Input) (Output, error) {
	return Output{Runs: []string{}}, nil
}
