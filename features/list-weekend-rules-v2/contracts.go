// Package listweekendrulesv2 lists weekend rules v2 with tiers.
package listweekendrulesv2

import (
	"context"

	"example.com/hotel-twin/store/tables"
	"github.com/everything-dies/mechanization-takes-command/factory"
	"github.com/everything-dies/mechanization-takes-command/platform"
	"github.com/everything-dies/mechanization-takes-command/store"
)

type Input struct{}

type Tier struct {
	Weekday      int32 `json:"weekday"`
	SurchargeBps int32 `json:"surchargeBps"`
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
	c := tables.WeekendRules.C
	rules, err := tables.WeekendRules.Find(ctx, env.Tx, store.All[tables.WeekendRule](), c.Name.Up())
	if err != nil {
		return Output{}, err
	}
	truncated := len(rules) > 200
	if truncated {
		rules = rules[:200]
	}
	out := make([]Rule, len(rules))
	tc := tables.WeekendRuleTiers.C
	for i, r := range rules {
		tiers, err := tables.WeekendRuleTiers.Find(ctx, env.Tx, tc.RuleID.Is(r.ID), tc.Weekday.Up())
		if err != nil {
			return Output{}, err
		}
		tierItems := make([]Tier, len(tiers))
		for j, t := range tiers {
			tierItems[j] = Tier{
				Weekday:      t.Weekday,
				SurchargeBps: t.SurchargeBps,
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
