// Package showlatecheckoutrule implements show late check out rule with tiers.
package showlatecheckoutrule

import (
	"context"

	"example.com/hotel-twin/store/tables"
	"github.com/everything-dies/mechanization-takes-command/factory"
	"github.com/everything-dies/mechanization-takes-command/platform"
	"github.com/everything-dies/mechanization-takes-command/store"
)

type Input struct{}
type Resource = tables.LateCheckOutRule

type Tier struct {
	CheckoutHour int32 `json:"checkoutHour"`
	FeeCents     int64 `json:"feeCents"`
}

type Output struct {
	ID     string `json:"id"`
	Name   string `json:"name"`
	Active bool   `json:"active"`
	Tiers  []Tier `json:"tiers"`
}

func Validate(_ Input) error                                   { return nil }
func Authorize(_ platform.Identity, _ Resource, _ Input) error { return nil }

func Steps(ctx context.Context, env factory.Env, row Resource, _ Input) (Output, error) {
	tiers := make([]Tier, 0)
	err := tables.LateCheckOutRuleTiers.Each(ctx, env.Tx, store.All(tables.LateCheckOutRuleTiers.C.RuleID.Is(row.ID)), func(t tables.LateCheckOutRuleTier) bool {
		tiers = append(tiers, Tier{
			CheckoutHour: t.CheckoutHour,
			FeeCents:     t.FeeCents,
		})
		return true
	}, tables.LateCheckOutRuleTiers.C.CheckoutHour.Up())
	if err != nil {
		return Output{}, err
	}
	return Output{
		ID:     row.ID,
		Name:   row.Name,
		Active: row.Active,
		Tiers:  tiers,
	}, nil
}
