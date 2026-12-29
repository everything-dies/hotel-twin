// Package showweekendrule implements show weekend rule with tiers.
package showweekendrule

import (
	"context"

	"example.com/hotel-twin/store/tables"
	"github.com/everything-dies/mechanization-takes-command/factory"
	"github.com/everything-dies/mechanization-takes-command/platform"
	"github.com/everything-dies/mechanization-takes-command/store"
)

type Input struct{}
type Resource = tables.WeekendRule

type Tier struct {
	Weekday      int32 `json:"weekday"`
	SurchargeBps int32 `json:"surchargeBps"`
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
	err := tables.WeekendRuleTiers.Each(ctx, env.Tx, store.All(tables.WeekendRuleTiers.C.RuleID.Is(row.ID)), func(t tables.WeekendRuleTier) bool {
		tiers = append(tiers, Tier{
			Weekday:      t.Weekday,
			SurchargeBps: t.SurchargeBps,
		})
		return true
	}, tables.WeekendRuleTiers.C.Weekday.Up())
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
