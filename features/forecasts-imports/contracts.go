// Package forecastsimports implements forecast imports search.
package forecastsimports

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

type ForecastItem struct {
	ID          string `json:"id"`
	Name        string `json:"name"`
	Status      string `json:"status"`
	HorizonDays int32  `json:"horizonDays"`
}

type Output struct {
	Items      []ForecastItem `json:"items"`
	NextCursor string         `json:"nextCursor,omitempty"`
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
	c := tables.Forecasts.C
	var preds []store.Filter[tables.Forecast]
	if after != "" {
		preds = append(preds, c.ID.Above(after))
	}
	if input.Status != "" {
		preds = append(preds, c.Status.Is(input.Status))
	}
	pred := store.All(preds...)
	var rows []tables.Forecast
	err := tables.Forecasts.Each(ctx, env.Tx, pred, func(row tables.Forecast) bool {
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
	items := make([]ForecastItem, len(rows))
	for i, r := range rows {
		items[i] = ForecastItem{
			ID:          r.ID,
			Name:        r.Name,
			Status:      r.Status,
			HorizonDays: r.HorizonDays,
		}
	}
	return Output{Items: items, NextCursor: nextCursor}, nil
}
