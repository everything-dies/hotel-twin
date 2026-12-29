// Package trialspause implements trial pause search.
package trialspause

import (
	"context"

	"example.com/hotel-twin/store/tables"
	"github.com/everything-dies/mechanization-takes-command/factory"
	"github.com/everything-dies/mechanization-takes-command/platform"
	"github.com/everything-dies/mechanization-takes-command/store"
)

type Input struct {
	Limit  int    `json:"limit"`
	Cursor string `json:"cursor"`
	After  string `json:"after"`
	Status string `json:"status"`
}

type TrialPauseItem struct {
	ID     string `json:"id"`
	Name   string `json:"name"`
	Status string `json:"status"`
}

type Output struct {
	Items      []TrialPauseItem `json:"items"`
	NextCursor string           `json:"nextCursor,omitempty"`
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
	c := tables.Trials.C
	var preds []store.Filter[tables.Trial]
	if after != "" {
		preds = append(preds, c.ID.Above(after))
	}
	if input.Status != "" {
		preds = append(preds, c.Status.Is(input.Status))
	}
	pred := store.All(preds...)
	var rows []tables.Trial
	err := tables.Trials.Each(ctx, env.Tx, pred, func(row tables.Trial) bool {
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
	items := make([]TrialPauseItem, len(rows))
	for i, r := range rows {
		items[i] = TrialPauseItem{
			ID:     r.ID,
			Name:   r.Name,
			Status: r.Status,
		}
	}
	return Output{Items: items, NextCursor: nextCursor}, nil
}
