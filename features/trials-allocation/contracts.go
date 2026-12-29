// Package trialsallocation implements trial room pool allocations search.
package trialsallocation

import (
	"context"

	"example.com/hotel-twin/store/tables"
	"github.com/everything-dies/mechanization-takes-command/factory"
	"github.com/everything-dies/mechanization-takes-command/platform"
	"github.com/everything-dies/mechanization-takes-command/store"
)

type Input struct {
	Limit   int    `json:"limit"`
	Cursor  string `json:"cursor"`
	After   string `json:"after"`
	TrialID string `json:"trialId"`
}

type TrialAllocationItem struct {
	ID      string `json:"id"`
	TrialID string `json:"trialId"`
	Name    string `json:"name"`
	Active  bool   `json:"active"`
}

type Output struct {
	Items      []TrialAllocationItem `json:"items"`
	NextCursor string                `json:"nextCursor,omitempty"`
}

func Validate(_ Input) error                       { return nil }
func Authorize(_ platform.Identity, _ Input) error { return nil }

func Steps(ctx context.Context, env factory.Env, input Input) (Output, error) {
	limit := input.Limit
	if limit <= 0 || limit > 100 {
		limit = 50
	}
	after := input.Cursor
	if after == "" {
		after = input.After
	}
	c := tables.TrialRoomPools.C
	var preds []store.Filter[tables.TrialRoomPool]
	if after != "" {
		preds = append(preds, c.ID.Above(after))
	}
	if input.TrialID != "" {
		preds = append(preds, c.TrialID.Is(input.TrialID))
	}
	pred := store.All(preds...)
	var rows []tables.TrialRoomPool
	err := tables.TrialRoomPools.Each(ctx, env.Tx, pred, func(row tables.TrialRoomPool) bool {
		rows = append(rows, row)
		return len(rows) <= limit
	}, c.ID.Up())
	if err != nil {
		return Output{}, err
	}
	var nextCursor string
	if len(rows) > limit {
		nextCursor = rows[limit-1].ID
		rows = rows[:limit]
	}
	items := make([]TrialAllocationItem, len(rows))
	for i, r := range rows {
		items[i] = TrialAllocationItem{
			ID:      r.ID,
			TrialID: r.TrialID,
			Name:    r.Name,
			Active:  r.Active,
		}
	}
	return Output{Items: items, NextCursor: nextCursor}, nil
}
