// Package forecasthistoryvalues returns distinct values for forecast history.
package forecasthistoryvalues

import (
	"context"
	"fmt"

	"example.com/hotel-twin/store/tables"
	"github.com/everything-dies/mechanization-takes-command/factory"
	"github.com/everything-dies/mechanization-takes-command/platform"
	"github.com/everything-dies/mechanization-takes-command/store"
)

type Input struct {
	ID string `json:"-" path:"id"`
}

type Output struct {
	Values    []string `json:"values"`
	Truncated bool     `json:"truncated"`
}

func Validate(Input) error                     { return nil }
func Authorize(platform.Identity, Input) error { return nil }

func Steps(ctx context.Context, env factory.Env, input Input) (Output, error) {
	c := tables.ForecastPeriods.C
	periods, err := tables.ForecastPeriods.Find(ctx, env.Tx, c.ForecastID.Is(input.ID))
	if err != nil {
		return Output{}, err
	}
	seen := make(map[string]bool)
	var values []string
	for _, p := range periods {
		val, _ := p.Multiplier.Value()
		s := fmt.Sprint(val)
		if !seen[s] {
			seen[s] = true
			values = append(values, s)
		}
	}
	if len(values) == 0 {
		forecasts, err := tables.Forecasts.Find(ctx, env.Tx, store.All[tables.Forecast]())
		if err == nil {
			for _, f := range forecasts {
				if !seen[f.Status] {
					seen[f.Status] = true
					values = append(values, f.Status)
				}
			}
		}
	}
	truncated := len(values) > 200
	if truncated {
		values = values[:200]
	}
	if values == nil {
		values = []string{}
	}
	return Output{Values: values, Truncated: truncated}, nil
}
