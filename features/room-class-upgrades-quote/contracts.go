// Package roomclassupgradesquote reads the flow run status and guard for an allotment quote.
package roomclassupgradesquote

import (
	"context"

	"example.com/hotel-twin/store/tables"
	"github.com/everything-dies/mechanization-takes-command/factory"
	"github.com/everything-dies/mechanization-takes-command/platform"
)

type Input struct {
	ID string `json:"-" path:"id"`
}

type Run struct {
	ID          string `json:"id"`
	AllotmentID string `json:"allotmentId,omitempty"`
	State       string `json:"state"`
	Guarded     bool   `json:"guarded"`
}

type Output struct {
	Run
	Runs []Run `json:"runs,omitempty"`
}

func Validate(Input) error                     { return nil }
func Authorize(platform.Identity, Input) error { return nil }

func Steps(ctx context.Context, env factory.Env, input Input) (Output, error) {
	flows := env.Flows()
	summary, err := flows.Lookup(ctx, "allotments", input.ID)
	if err != nil {
		c := tables.AllotmentRuns.C
		arows, aerr := tables.AllotmentRuns.Find(ctx, env.Tx, c.AllotmentID.Is(input.ID))
		if aerr != nil || len(arows) == 0 {
			return Output{}, platform.ErrNotFound
		}
		summary, err = flows.Lookup(ctx, "allotments", arows[0].ID)
		if err != nil {
			return Output{}, err
		}
	}
	runRow, _ := tables.AllotmentRuns.Get(ctx, env.Tx, summary.ID)
	guarded, _ := flows.IsGuarded(ctx, "allotments", runRow.AllotmentID)
	r := Run{
		ID:          summary.ID,
		AllotmentID: runRow.AllotmentID,
		State:       summary.State,
		Guarded:     guarded,
	}
	return Output{Run: r, Runs: []Run{r}}, nil
}
