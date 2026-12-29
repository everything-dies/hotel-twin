// Package createpetboardingboardrule implements create pet boarding board rule.
package createpetboardingboardrule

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

func Validate(input Input) error                   { return input.Validate() }
func Authorize(_ platform.Identity, _ Input) error { return nil }

func Steps(ctx context.Context, env factory.Env, input Input) (Output, error) {
	id := env.NewID()
	active := true
	if input.Active != nil {
		active = *input.Active
	}
	row := tables.PetBoardingBoardRule{
		ID:     id,
		Name:   input.Name,
		Active: active,
	}
	row.UpdatedAt.Time, row.UpdatedAt.Valid = env.Clock.Now(), true
	stored, err := tables.PetBoardingBoardRules.Put(ctx, env.Tx, row, platform.Absent)
	if err != nil {
		return Output{}, err
	}
	tiers := make([]Tier, 0, len(input.Tiers))
	for _, t := range input.Tiers {
		tier := tables.PetBoardingBoardTier{
			ID:        env.NewID(),
			RuleID:    stored.ID,
			PetTypeID: t.PetTypeID,
			FeeCents:  t.FeeCents,
		}
		if _, err := tables.PetBoardingBoardTiers.Put(ctx, env.Tx, tier, platform.Absent); err != nil {
			return Output{}, err
		}
		tiers = append(tiers, t)
	}
	return Output{
		ID:     stored.ID,
		Name:   stored.Name,
		Active: stored.Active,
		Tiers:  tiers,
	}, nil
}

func Audit(_ Input, output Output) factory.Change {
	return factory.Change{Subject: "pet_boarding_board_rules/" + output.ID}
}
