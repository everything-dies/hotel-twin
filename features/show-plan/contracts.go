// Package showplan implements show plan.
package showplan

import (
	"context"

	"example.com/hotel-twin/lib/plan"
	"example.com/hotel-twin/store/tables"
	"github.com/everything-dies/mechanization-takes-command/factory"
	"github.com/everything-dies/mechanization-takes-command/platform"
	"github.com/everything-dies/mechanization-takes-command/store"
)

type Input struct{}
type Resource = tables.Plan

type Output struct {
	ID        string          `json:"id"`
	Name      string          `json:"name"`
	Status    string          `json:"status"`
	RateCodes []plan.RateCode `json:"rateCodes"`
}

func Validate(_ Input) error                                   { return nil }
func Authorize(_ platform.Identity, _ Resource, _ Input) error { return nil }

func Steps(ctx context.Context, env factory.Env, row Resource, _ Input) (Output, error) {
	rates := make([]plan.RateCode, 0)
	err := tables.PlanRateCodes.Each(ctx, env.Tx, store.All(tables.PlanRateCodes.C.PlanID.Is(row.ID)), func(r tables.PlanRateCode) bool {
		rates = append(rates, plan.RateCode{
			Code:      r.Code,
			Currency:  r.Currency,
			BaseCents: r.BaseCents,
		})
		return true
	}, tables.PlanRateCodes.C.Code.Up())
	if err != nil {
		return Output{}, err
	}
	return Output{
		ID:        row.ID,
		Name:      row.Name,
		Status:    row.Status,
		RateCodes: rates,
	}, nil
}
