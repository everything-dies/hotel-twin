// Package restoretrialhistory implements cached restore trial history.
package restoretrialhistory

import (
	"context"
	"encoding/json"

	"example.com/hotel-twin/store/tables"
	"github.com/everything-dies/mechanization-takes-command/factory"
	"github.com/everything-dies/mechanization-takes-command/platform"
)

type Input struct {
	TrialID string `json:"trialId"`
}

type RevisionItem struct {
	Revision int32           `json:"revision"`
	Snapshot json.RawMessage `json:"snapshot"`
}

type Output struct {
	TrialID   string         `json:"trialId"`
	Revisions []RevisionItem `json:"revisions"`
}

func Validate(_ Input) error                       { return nil }
func Authorize(_ platform.Identity, _ Input) error { return nil }

func Steps(ctx context.Context, env factory.Env, input Input) (Output, error) {
	c := tables.TrialRevisions.C
	rows, err := tables.TrialRevisions.Find(ctx, env.Tx, c.TrialID.Is(input.TrialID), c.Revision.Up())
	if err != nil {
		return Output{}, err
	}
	revisions := make([]RevisionItem, len(rows))
	for i, r := range rows {
		revisions[i] = RevisionItem{Revision: r.Revision, Snapshot: r.Snapshot}
	}
	return Output{TrialID: input.TrialID, Revisions: revisions}, nil
}
