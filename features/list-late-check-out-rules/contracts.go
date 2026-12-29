// Package listlatecheckoutrules lists late check out rules with tiers.
package listlatecheckoutrules

import (
	"context"

	"example.com/hotel-twin/store/tables"
	"github.com/everything-dies/mechanization-takes-command/factory"
	"github.com/everything-dies/mechanization-takes-command/platform"
	"github.com/everything-dies/mechanization-takes-command/store"
)

type Input struct{}

type Tier struct {
	CheckoutHour int32 `json:"checkoutHour"`
	FeeCents     int64 `json:"feeCents"`
}

type Rule struct {
	ID     string `json:"id"`
	Name   string `json:"name"`
	Active bool   `json:"active"`
	Tiers  []Tier `json:"tiers"`
}

type Output struct {
	Rules     []Rule `json:"rules"`
	Truncated bool   `json:"truncated"`
}

func Validate(Input) error                     { return nil }
func Authorize(platform.Identity, Input) error { return nil }

func Steps(ctx context.Context, env factory.Env, _ Input) (Output, error) {
	c := tables.LateCheckOutRules.C
	rules, err := tables.LateCheckOutRules.Find(ctx, env.Tx, store.All[tables.LateCheckOutRule](), c.Name.Up())
	if err != nil {
		return Output{}, err
	}
	truncated := len(rules) > 200
	if truncated {
		rules = rules[:200]
	}
	out := make([]Rule, len(rules))
	tc := tables.LateCheckOutRuleTiers.C
	for i, r := range rules {
		tiers, err := tables.LateCheckOutRuleTiers.Find(ctx, env.Tx, tc.RuleID.Is(r.ID), tc.CheckoutHour.Up())
		if err != nil {
			return Output{}, err
		}
		tierItems := make([]Tier, len(tiers))
		for j, t := range tiers {
			tierItems[j] = Tier{
				CheckoutHour: t.CheckoutHour,
				FeeCents:     t.FeeCents,
			}
		}
		out[i] = Rule{
			ID:     r.ID,
			Name:   r.Name,
			Active: r.Active,
			Tiers:  tierItems,
		}
	}
	return Output{Rules: out, Truncated: truncated}, nil
}
