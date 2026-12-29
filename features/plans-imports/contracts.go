// Package plansimports implements plans imports search.
package plansimports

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

type PlanItem struct {
	ID             string `json:"id"`
	Name           string `json:"name"`
	Status         string `json:"status"`
	RateCodesCount int    `json:"rateCodesCount"`
}

type Output struct {
	Items      []PlanItem `json:"items"`
	NextCursor string     `json:"nextCursor,omitempty"`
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
	c := tables.Plans.C
	var preds []store.Filter[tables.Plan]
	if after != "" {
		preds = append(preds, c.ID.Above(after))
	}
	if input.Status != "" {
		preds = append(preds, c.Status.Is(input.Status))
	}
	pred := store.All(preds...)
	var rows []tables.Plan
	err := tables.Plans.Each(ctx, env.Tx, pred, func(row tables.Plan) bool {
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
	items := make([]PlanItem, len(rows))
	for i, r := range rows {
		count, _ := tables.PlanRateCodes.Count(ctx, env.Tx, tables.PlanRateCodes.C.PlanID.Is(r.ID))
		items[i] = PlanItem{
			ID:             r.ID,
			Name:           r.Name,
			Status:         r.Status,
			RateCodesCount: int(count),
		}
	}
	return Output{Items: items, NextCursor: nextCursor}, nil
}
