// Package listcancellationpoliciesv2 lists cancellation policies with plan usage counts.
package listcancellationpoliciesv2

import (
	"context"

	"example.com/hotel-twin/store/tables"
	"github.com/everything-dies/mechanization-takes-command/factory"
	"github.com/everything-dies/mechanization-takes-command/platform"
	"github.com/everything-dies/mechanization-takes-command/store"
)

type Input struct{}

type PolicyItem struct {
	ID          string `json:"id"`
	Name        string `json:"name"`
	CutoffHours int32  `json:"cutoffHours"`
	PenaltyBps  int32  `json:"penaltyBps"`
	Active      bool   `json:"active"`
	PlansCount  int    `json:"plansCount"`
}

type Output struct {
	Policies  []PolicyItem `json:"policies"`
	Truncated bool         `json:"truncated"`
}

func Validate(Input) error                     { return nil }
func Authorize(platform.Identity, Input) error { return nil }

func Steps(ctx context.Context, env factory.Env, _ Input) (Output, error) {
	c := tables.CancellationPolicies.C
	policies, err := tables.CancellationPolicies.Find(ctx, env.Tx, store.All[tables.CancellationPolicy](), c.Name.Up())
	if err != nil {
		return Output{}, err
	}
	truncated := len(policies) > 200
	if truncated {
		policies = policies[:200]
	}
	out := make([]PolicyItem, len(policies))
	links := tables.PlanRuleLinks.C
	for i, p := range policies {
		count, err := tables.PlanRuleLinks.Count(ctx, env.Tx, store.All(links.RuleKind.Is("cancellation-policy"), links.RuleID.Is(p.ID)))
		if err != nil {
			return Output{}, err
		}
		out[i] = PolicyItem{
			ID:          p.ID,
			Name:        p.Name,
			CutoffHours: p.CutoffHours,
			PenaltyBps:  p.PenaltyBps,
			Active:      p.Active,
			PlansCount:  int(count),
		}
	}
	return Output{Policies: out, Truncated: truncated}, nil
}
