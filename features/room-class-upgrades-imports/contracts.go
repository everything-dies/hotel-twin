// Package roomclassupgradesimports implements room class upgrade imports search.
package roomclassupgradesimports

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
	Name   string `json:"name"`
}

type UpgradeItem struct {
	ID       string `json:"id"`
	Name     string `json:"name"`
	Position int64  `json:"position"`
	Active   bool   `json:"active"`
}

type Output struct {
	Items      []UpgradeItem `json:"items"`
	NextCursor string        `json:"nextCursor,omitempty"`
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
	c := tables.RoomClassUpgrades.C
	var preds []store.Filter[tables.RoomClassUpgrade]
	if after != "" {
		preds = append(preds, c.ID.Above(after))
	}
	if input.Name != "" {
		preds = append(preds, c.Name.Is(input.Name))
	}
	pred := store.All(preds...)
	var rows []tables.RoomClassUpgrade
	err := tables.RoomClassUpgrades.Each(ctx, env.Tx, pred, func(row tables.RoomClassUpgrade) bool {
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
	items := make([]UpgradeItem, len(rows))
	for i, r := range rows {
		items[i] = UpgradeItem{
			ID:       r.ID,
			Name:     r.Name,
			Position: r.Position,
			Active:   r.Active,
		}
	}
	return Output{Items: items, NextCursor: nextCursor}, nil
}
