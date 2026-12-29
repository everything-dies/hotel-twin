// Package resortleviesimports implements resort levies imports search.
package resortleviesimports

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
}

type LevyImportItem struct {
	ID      string `json:"id"`
	Name    string `json:"name"`
	RateBps int32  `json:"rateBps"`
	Active  bool   `json:"active"`
}

type Output struct {
	Items      []LevyImportItem `json:"items"`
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
	c := tables.ResortLevies.C
	var preds []store.Filter[tables.ResortLevy]
	if after != "" {
		preds = append(preds, c.ID.Above(after))
	}
	pred := store.All(preds...)
	var rows []tables.ResortLevy
	err := tables.ResortLevies.Each(ctx, env.Tx, pred, func(row tables.ResortLevy) bool {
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
	items := make([]LevyImportItem, len(rows))
	for i, r := range rows {
		items[i] = LevyImportItem{
			ID:      r.ID,
			Name:    r.Name,
			RateBps: r.RateBps,
			Active:  r.Active,
		}
	}
	return Output{Items: items, NextCursor: nextCursor}, nil
}
