// Package listextrachildboardrules lists extra child board rules with waivers.
package listextrachildboardrules

import (
	"context"

	"example.com/hotel-twin/store/tables"
	"github.com/everything-dies/mechanization-takes-command/factory"
	"github.com/everything-dies/mechanization-takes-command/platform"
	"github.com/everything-dies/mechanization-takes-command/store"
)

type Input struct{}

type Waiver struct {
	ChildAgeID string `json:"childAgeId"`
	Waived     bool   `json:"waived"`
}

type Rule struct {
	ID       string   `json:"id"`
	Name     string   `json:"name"`
	FeeCents int64    `json:"feeCents"`
	Active   bool     `json:"active"`
	Waivers  []Waiver `json:"waivers"`
}

type Output struct {
	Rules     []Rule `json:"rules"`
	Truncated bool   `json:"truncated"`
}

func Validate(Input) error                     { return nil }
func Authorize(platform.Identity, Input) error { return nil }

func Steps(ctx context.Context, env factory.Env, _ Input) (Output, error) {
	c := tables.ExtraChildBoardRules.C
	rules, err := tables.ExtraChildBoardRules.Find(ctx, env.Tx, store.All[tables.ExtraChildBoardRule](), c.Name.Up())
	if err != nil {
		return Output{}, err
	}
	truncated := len(rules) > 200
	if truncated {
		rules = rules[:200]
	}
	out := make([]Rule, len(rules))
	wc := tables.ExtraChildBoardWaivers.C
	for i, r := range rules {
		waivers, err := tables.ExtraChildBoardWaivers.Find(ctx, env.Tx, wc.RuleID.Is(r.ID), wc.ChildAgeID.Up())
		if err != nil {
			return Output{}, err
		}
		waiverItems := make([]Waiver, len(waivers))
		for j, w := range waivers {
			waiverItems[j] = Waiver{
				ChildAgeID: w.ChildAgeID,
				Waived:     w.Waived,
			}
		}
		out[i] = Rule{
			ID:       r.ID,
			Name:     r.Name,
			FeeCents: r.FeeCents,
			Active:   r.Active,
			Waivers:  waiverItems,
		}
	}
	return Output{Rules: out, Truncated: truncated}, nil
}
