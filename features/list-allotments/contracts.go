// Package listallotments shows brand runs and current row guards.
package listallotments

import (
	"context"

	"example.com/hotel-twin/store/tables"
	"github.com/everything-dies/mechanization-takes-command/factory"
	"github.com/everything-dies/mechanization-takes-command/platform"
)

type Input struct{}
type Run struct {
	ID          string `json:"id"`
	AllotmentID string `json:"allotmentId"`
	State       string `json:"state"`
	Guarded     bool   `json:"guarded"`
}

type Output struct {
	Runs []Run `json:"runs"`
}

func Validate(Input) error                     { return nil }
func Authorize(platform.Identity, Input) error { return nil }

func Steps(ctx context.Context, env factory.Env, _ Input) (Output, error) {
	flows := env.Flows()
	out := Output{Runs: []Run{}}
	filter := platform.FlowRunFilter{Limit: 100}
	for {
		page, err := flows.List(ctx, "allotments", filter)
		if err != nil {
			return Output{}, err
		}
		for _, summary := range page {
			run, err := tables.AllotmentRuns.Get(ctx, env.Tx, summary.ID)
			if err != nil {
				return Output{}, err
			}
			guarded, err := flows.IsGuarded(ctx, "allotments", run.AllotmentID)
			if err != nil {
				return Output{}, err
			}
			out.Runs = append(out.Runs, Run{ID: summary.ID, AllotmentID: run.AllotmentID, State: summary.State, Guarded: guarded})
			filter.AfterID = summary.ID
		}
		if len(page) < filter.Limit {
			return out, nil
		}
	}
}
