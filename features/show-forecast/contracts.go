// Package showforecast implements show forecast.
package showforecast

import (
	"context"
	"fmt"
	"time"

	"example.com/hotel-twin/store/tables"
	"github.com/everything-dies/mechanization-takes-command/factory"
	"github.com/everything-dies/mechanization-takes-command/platform"
	"github.com/everything-dies/mechanization-takes-command/store"
)

type Input struct{}
type Resource = tables.Forecast

type Period struct {
	StartsOn   string `json:"startsOn"`
	EndsOn     string `json:"endsOn"`
	Multiplier string `json:"multiplier"`
}

type Output struct {
	ID          string   `json:"id"`
	Name        string   `json:"name"`
	Status      string   `json:"status"`
	HorizonDays int32    `json:"horizonDays"`
	Periods     []Period `json:"periods"`
}

func Validate(_ Input) error                                   { return nil }
func Authorize(_ platform.Identity, _ Resource, _ Input) error { return nil }

func Steps(ctx context.Context, env factory.Env, row Resource, _ Input) (Output, error) {
	periods := make([]Period, 0)
	err := tables.ForecastPeriods.Each(ctx, env.Tx, store.All(tables.ForecastPeriods.C.ForecastID.Is(row.ID)), func(r tables.ForecastPeriod) bool {
		var mult string
		if val, err := r.Multiplier.Value(); err == nil && val != nil {
			mult = fmt.Sprint(val)
		}
		p := Period{
			Multiplier: mult,
		}
		if r.StartsOn.Valid {
			p.StartsOn = r.StartsOn.Time.Format(time.DateOnly)
		}
		if r.EndsOn.Valid {
			p.EndsOn = r.EndsOn.Time.Format(time.DateOnly)
		}
		periods = append(periods, p)
		return true
	}, tables.ForecastPeriods.C.StartsOn.Up())
	if err != nil {
		return Output{}, err
	}
	return Output{
		ID:          row.ID,
		Name:        row.Name,
		Status:      row.Status,
		HorizonDays: row.HorizonDays,
		Periods:     periods,
	}, nil
}
