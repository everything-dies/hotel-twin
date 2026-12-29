// Package showplanv3 implements show plan v3 with meal package runs.
package showplanv3

import (
	"context"
	"encoding/json"

	"example.com/hotel-twin/lib/plan"
	"example.com/hotel-twin/store/tables"
	"github.com/everything-dies/mechanization-takes-command/factory"
	"github.com/everything-dies/mechanization-takes-command/platform"
	"github.com/everything-dies/mechanization-takes-command/store"
)

type Input struct{}
type Resource = tables.Plan

type MealPackageRunItem struct {
	ID            string          `json:"id"`
	Status        string          `json:"status"`
	Enrolled      bool            `json:"enrolled"`
	ResultPayload json.RawMessage `json:"resultPayload,omitempty"`
}

type Output struct {
	ID           string               `json:"id"`
	Name         string               `json:"name"`
	Status       string               `json:"status"`
	RateCodes    []plan.RateCode      `json:"rateCodes"`
	MealPackages []MealPackageRunItem `json:"mealPackages"`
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

	packages := make([]MealPackageRunItem, 0)
	err = tables.MealPackageRuns.Each(ctx, env.Tx, store.All(tables.MealPackageRuns.C.PlanID.Is(row.ID)), func(m tables.MealPackageRun) bool {
		item := MealPackageRunItem{
			ID:       m.ID,
			Status:   m.Status,
			Enrolled: m.Enrolled,
		}
		if len(m.ResultPayload) > 0 {
			item.ResultPayload = json.RawMessage(m.ResultPayload)
		}
		packages = append(packages, item)
		return true
	}, tables.MealPackageRuns.C.ID.Up())
	if err != nil {
		return Output{}, err
	}

	return Output{
		ID:           row.ID,
		Name:         row.Name,
		Status:       row.Status,
		RateCodes:    rates,
		MealPackages: packages,
	}, nil
}
