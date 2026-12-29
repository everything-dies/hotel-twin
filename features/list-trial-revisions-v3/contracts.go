// Package listtrialrevisionsv3 lists revisions for a trial.
package listtrialrevisionsv3

import (
	"context"
	"encoding/json"
	"strings"
	"time"

	"example.com/hotel-twin/store/tables"
	"github.com/everything-dies/mechanization-takes-command/factory"
	"github.com/everything-dies/mechanization-takes-command/platform"
)

type Input struct {
	ID string `json:"-" path:"id"`
}

type Item struct {
	ID        string          `json:"id"`
	TrialID   string          `json:"trialId"`
	Revision  int32           `json:"revision"`
	Snapshot  json.RawMessage `json:"snapshot"`
	CreatedAt string          `json:"createdAt,omitempty"`
}

type Output struct {
	Revisions []Item `json:"revisions"`
	Truncated bool   `json:"truncated"`
}

func Validate(input Input) error {
	if strings.TrimSpace(input.ID) == "" {
		return platform.FieldError{Field: "id", Message: "is required"}
	}
	return nil
}

func Authorize(platform.Identity, Input) error { return nil }

func Steps(ctx context.Context, env factory.Env, input Input) (Output, error) {
	if _, err := tables.Trials.Get(ctx, env.Tx, input.ID); err != nil {
		return Output{}, err
	}
	c := tables.TrialRevisions.C
	rows, err := tables.TrialRevisions.Find(ctx, env.Tx, c.TrialID.Is(input.ID), c.Revision.Up())
	if err != nil {
		return Output{}, err
	}
	truncated := len(rows) > 200
	if truncated {
		rows = rows[:200]
	}
	revisions := make([]Item, len(rows))
	for i, r := range rows {
		it := Item{
			ID:       r.ID,
			TrialID:  r.TrialID,
			Revision: r.Revision,
			Snapshot: json.RawMessage(r.Snapshot),
		}
		if r.CreatedAt.Valid {
			it.CreatedAt = r.CreatedAt.Time.Format(time.RFC3339)
		}
		revisions[i] = it
	}
	return Output{Revisions: revisions, Truncated: truncated}, nil
}
