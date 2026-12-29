// Package showpetboardingboardrule implements show pet boarding board rule with tiers.
package showpetboardingboardrule

import (
	"context"

	"example.com/hotel-twin/store/tables"
	"github.com/everything-dies/mechanization-takes-command/factory"
	"github.com/everything-dies/mechanization-takes-command/platform"
	"github.com/everything-dies/mechanization-takes-command/store"
)

type Input struct{}
type Resource = tables.PetBoardingBoardRule

type Tier struct {
	PetTypeID string `json:"petTypeId"`
	FeeCents  int64  `json:"feeCents"`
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
	err := tables.PetBoardingBoardTiers.Each(ctx, env.Tx, store.All(tables.PetBoardingBoardTiers.C.RuleID.Is(row.ID)), func(t tables.PetBoardingBoardTier) bool {
		tiers = append(tiers, Tier{
			PetTypeID: t.PetTypeID,
			FeeCents:  t.FeeCents,
		})
		return true
	}, tables.PetBoardingBoardTiers.C.PetTypeID.Up())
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
