// Package listroomclassexclusions implements paged room class exclusions search.
package listroomclassexclusions

import (
	"context"

	"example.com/hotel-twin/store/tables"
	"github.com/everything-dies/mechanization-takes-command/factory"
	"github.com/everything-dies/mechanization-takes-command/platform"
	"github.com/everything-dies/mechanization-takes-command/store"
)

type Input struct {
	Limit  int    `json:"-" query:"limit"`
	Cursor string `json:"-" query:"cursor"`
	After  string `json:"-" query:"after"`
}

type ExclusionItem struct {
	ID               string `json:"id"`
	Name             string `json:"name"`
	CurrentVersionID string `json:"currentVersionId,omitempty"`
}

type Output struct {
	Items      []ExclusionItem `json:"items"`
	NextCursor string          `json:"nextCursor,omitempty"`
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
	c := tables.RoomClassExclusions.C
	var preds []store.Filter[tables.RoomClassExclusion]
	if after != "" {
		preds = append(preds, c.ID.Above(after))
	}
	pred := store.All(preds...)
	var rows []tables.RoomClassExclusion
	err := tables.RoomClassExclusions.Each(ctx, env.Tx, pred, func(row tables.RoomClassExclusion) bool {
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
	items := make([]ExclusionItem, len(rows))
	for i, r := range rows {
		items[i] = ExclusionItem{
			ID:               r.ID,
			Name:             r.Name,
			CurrentVersionID: r.CurrentVersionID.String,
		}
	}
	return Output{Items: items, NextCursor: nextCursor}, nil
}
