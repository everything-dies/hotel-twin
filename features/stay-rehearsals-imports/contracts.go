// Package stayrehearsalsimports implements stay rehearsals imports search.
package stayrehearsalsimports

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

type RehearsalItem struct {
	ID     string `json:"id"`
	Label  string `json:"label"`
	Nights int32  `json:"nights"`
}

type Output struct {
	Items      []RehearsalItem `json:"items"`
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
	c := tables.StayRehearsals.C
	var preds []store.Filter[tables.StayRehearsal]
	if after != "" {
		preds = append(preds, c.ID.Above(after))
	}
	pred := store.All(preds...)
	var rows []tables.StayRehearsal
	err := tables.StayRehearsals.Each(ctx, env.Tx, pred, func(row tables.StayRehearsal) bool {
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
	items := make([]RehearsalItem, len(rows))
	for i, r := range rows {
		items[i] = RehearsalItem{
			ID:     r.ID,
			Label:  r.Label,
			Nights: r.Nights,
		}
	}
	return Output{Items: items, NextCursor: nextCursor}, nil
}
