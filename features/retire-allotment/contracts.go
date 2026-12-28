// Package retireallotment removes a terminal run and its stored result.
package retireallotment

import (
	"context"

	"example.com/hotel-twin/store/tables"
	"github.com/everything-dies/mechanization-takes-command/factory"
	"github.com/everything-dies/mechanization-takes-command/platform"
)

type Input struct {
	ID string `path:"p" json:"-"`
}

type Output struct {
	ID string `json:"id"`
}

func Validate(Input) error                     { return nil }
func Authorize(platform.Identity, Input) error { return nil }

func Steps(ctx context.Context, env factory.Env, input Input) (Output, error) {
	flows := env.Flows()
	run, err := flows.Lookup(ctx, "allotments", input.ID)
	if err != nil {
		return Output{}, err
	}
	if err := flows.Retire(ctx, "allotments", run.ID); err != nil {
		return Output{}, err
	}
	return Output{ID: run.ID}, tables.AllotmentRuns.Delete(ctx, env.Tx, run.ID)
}

func Audit(_ Input, out Output) factory.Change {
	return factory.Change{Subject: "allotment_runs/" + out.ID}
}
