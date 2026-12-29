// Package listseasons lists shared seasons with their windows.
package listseasons

import (
	"context"
	"time"

	"example.com/hotel-twin/store/tables"
	"github.com/everything-dies/mechanization-takes-command/factory"
	"github.com/everything-dies/mechanization-takes-command/platform"
	"github.com/everything-dies/mechanization-takes-command/store"
)

type Input struct{}

type Window struct {
	ID       string `json:"id"`
	StartsOn string `json:"startsOn"`
	EndsOn   string `json:"endsOn"`
}

type SeasonItem struct {
	ID      string   `json:"id"`
	Code    string   `json:"code"`
	Name    string   `json:"name"`
	Active  bool     `json:"active"`
	Windows []Window `json:"windows"`
}

type Output struct {
	Seasons   []SeasonItem `json:"seasons"`
	Truncated bool         `json:"truncated"`
}

func Validate(Input) error                     { return nil }
func Authorize(platform.Identity, Input) error { return nil }

func Steps(ctx context.Context, env factory.Env, _ Input) (Output, error) {
	sc := tables.Seasons.C
	seasons, err := tables.Seasons.Find(ctx, env.Tx, store.All[tables.Season](), sc.Code.Up())
	if err != nil {
		return Output{}, err
	}
	truncated := len(seasons) > 200
	if truncated {
		seasons = seasons[:200]
	}
	out := make([]SeasonItem, len(seasons))
	wc := tables.SeasonWindows.C
	for i, s := range seasons {
		windows, err := tables.SeasonWindows.Find(ctx, env.Tx, wc.SeasonID.Is(s.ID), wc.StartsOn.Up())
		if err != nil {
			return Output{}, err
		}
		winItems := make([]Window, len(windows))
		for j, w := range windows {
			item := Window{ID: w.ID}
			if w.StartsOn.Valid {
				item.StartsOn = w.StartsOn.Time.Format(time.DateOnly)
			}
			if w.EndsOn.Valid {
				item.EndsOn = w.EndsOn.Time.Format(time.DateOnly)
			}
			winItems[j] = item
		}
		out[i] = SeasonItem{
			ID:      s.ID,
			Code:    s.Code,
			Name:    s.Name,
			Active:  s.Active,
			Windows: winItems,
		}
	}
	return Output{Seasons: out, Truncated: truncated}, nil
}
