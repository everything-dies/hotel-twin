// Package listpetboardingboardrules lists pet boarding board rules with tiers.
package listpetboardingboardrules

import (
	"context"

	"example.com/hotel-twin/store/tables"
	"github.com/everything-dies/mechanization-takes-command/factory"
	"github.com/everything-dies/mechanization-takes-command/platform"
	"github.com/everything-dies/mechanization-takes-command/store"
)

type Input struct{}

type Tier struct {
	PetTypeID string `json:"petTypeId"`
	FeeCents  int64  `json:"feeCents"`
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
	c := tables.PetBoardingBoardRules.C
	rules, err := tables.PetBoardingBoardRules.Find(ctx, env.Tx, store.All[tables.PetBoardingBoardRule](), c.Name.Up())
	if err != nil {
		return Output{}, err
	}
	truncated := len(rules) > 200
	if truncated {
		rules = rules[:200]
	}
	out := make([]Rule, len(rules))
	tc := tables.PetBoardingBoardTiers.C
	for i, r := range rules {
		tiers, err := tables.PetBoardingBoardTiers.Find(ctx, env.Tx, tc.RuleID.Is(r.ID), tc.PetTypeID.Up())
		if err != nil {
			return Output{}, err
		}
		tierItems := make([]Tier, len(tiers))
		for j, t := range tiers {
			tierItems[j] = Tier{
				PetTypeID: t.PetTypeID,
				FeeCents:  t.FeeCents,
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
