// Package listplansv2 lists plans with rate-code summaries.
package listplansv2

import (
	"context"

	"example.com/hotel-twin/lib/plan"
	"example.com/hotel-twin/store/tables"
	"github.com/everything-dies/mechanization-takes-command/factory"
	"github.com/everything-dies/mechanization-takes-command/platform"
	"github.com/everything-dies/mechanization-takes-command/store"
)

type Input struct{}

type PlanItem struct {
	ID        string          `json:"id"`
	Name      string          `json:"name"`
	Status    string          `json:"status"`
	RateCodes []plan.RateCode `json:"rateCodes"`
}

type Output struct {
	Plans     []PlanItem `json:"plans"`
	Truncated bool       `json:"truncated"`
}

func Validate(Input) error                     { return nil }
func Authorize(platform.Identity, Input) error { return nil }

func Steps(ctx context.Context, env factory.Env, _ Input) (Output, error) {
	c := tables.Plans.C
	plans, err := tables.Plans.Find(ctx, env.Tx, store.All[tables.Plan](), c.Name.Up())
	if err != nil {
		return Output{}, err
	}
	truncated := len(plans) > 200
	if truncated {
		plans = plans[:200]
	}
	out := make([]PlanItem, len(plans))
	rc := tables.PlanRateCodes.C
	for i, p := range plans {
		codes, err := tables.PlanRateCodes.Find(ctx, env.Tx, rc.PlanID.Is(p.ID), rc.Code.Up())
		if err != nil {
			return Output{}, err
		}
		rateCodes := make([]plan.RateCode, len(codes))
		for j, code := range codes {
			rateCodes[j] = plan.RateCode{
				Code:      code.Code,
				Currency:  code.Currency,
				BaseCents: code.BaseCents,
			}
		}
		out[i] = PlanItem{
			ID:        p.ID,
			Name:      p.Name,
			Status:    p.Status,
			RateCodes: rateCodes,
		}
	}
	return Output{Plans: out, Truncated: truncated}, nil
}
