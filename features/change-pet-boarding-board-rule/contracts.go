// Package changepetboardingboardrule implements change pet boarding board rule.
package changepetboardingboardrule

import (
	"context"
	"strings"

	"example.com/hotel-twin/store/tables"
	"github.com/everything-dies/mechanization-takes-command/factory"
	"github.com/everything-dies/mechanization-takes-command/platform"
)

type Tier struct {
	PetTypeID string `json:"petTypeId"`
	FeeCents  int64  `json:"feeCents"`
}

type Input struct {
	Name   string `json:"name"`
	Active *bool  `json:"active,omitempty"`
	Tiers  []Tier `json:"tiers"`
}

type Resource = tables.PetBoardingBoardRule

type Output struct {
	ID     string `json:"id"`
	Name   string `json:"name"`
	Active bool   `json:"active"`
	Tiers  []Tier `json:"tiers"`
}

func (input Input) Validate() error {
	if strings.TrimSpace(input.Name) == "" {
		return platform.FieldError{Field: "name", Message: "is required"}
	}
	for _, t := range input.Tiers {
		if strings.TrimSpace(t.PetTypeID) == "" {
			return platform.FieldError{Field: "tiers.petTypeId", Message: "is required"}
		}
		if t.FeeCents < 0 {
			return platform.FieldError{Field: "tiers.feeCents", Message: "must be nonnegative"}
		}
	}
	return nil
}

func Validate(input Input) error                               { return input.Validate() }
func Authorize(_ platform.Identity, _ Resource, _ Input) error { return nil }

func Apply(ctx context.Context, env factory.Env, row Resource, input Input) (Resource, Output, error) {
	row.Name = input.Name
	if input.Active != nil {
		row.Active = *input.Active
	}
	row.UpdatedAt.Time, row.UpdatedAt.Valid = env.Clock.Now(), true

	if err := tables.PetBoardingBoardTiers.DeleteWhere(ctx, env.Tx, tables.PetBoardingBoardTiers.C.RuleID.Is(row.ID)); err != nil {
		return row, Output{}, err
	}
	tiers := make([]Tier, 0, len(input.Tiers))
	for _, t := range input.Tiers {
		tier := tables.PetBoardingBoardTier{
			ID:        env.NewID(),
			RuleID:    row.ID,
			PetTypeID: t.PetTypeID,
			FeeCents:  t.FeeCents,
		}
		if _, err := tables.PetBoardingBoardTiers.Put(ctx, env.Tx, tier, platform.Absent); err != nil {
			return row, Output{}, err
		}
		tiers = append(tiers, t)
	}
	return row, Output{
		ID:     row.ID,
		Name:   row.Name,
		Active: row.Active,
		Tiers:  tiers,
	}, nil
}
