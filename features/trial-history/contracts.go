// Package trialhistory reads a trial's revisions in order.
package trialhistory

import (
	"context"
	"encoding/json"

	"example.com/hotel-twin/store/tables"
	"github.com/everything-dies/mechanization-takes-command/factory"
	"github.com/everything-dies/mechanization-takes-command/platform"
)

type Input struct {
	ID string `json:"-" path:"p"`
}

type Revision struct {
	Revision int32           `json:"revision"`
	Snapshot json.RawMessage `json:"snapshot"`
}

type Output struct {
	Revisions []Revision `json:"revisions"`
}

func Validate(Input) error                     { return nil }
func Authorize(platform.Identity, Input) error { return nil }

func Steps(ctx context.Context, env factory.Env, input Input) (Output, error) {
	c := tables.TrialRevisions.C
	rows, err := tables.TrialRevisions.Find(ctx, env.Tx, c.TrialID.Is(input.ID), c.Revision.Up())
	if err != nil {
		return Output{}, err
	}
	out := Output{Revisions: make([]Revision, len(rows))}
	for i, row := range rows {
		out.Revisions[i] = Revision{Revision: row.Revision, Snapshot: row.Snapshot}
	}
	return out, nil
}
