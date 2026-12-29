// Package createweekendrule implements create weekend rule.
package createweekendrule

import (
	"context"
	"strings"

	"example.com/hotel-twin/store/tables"
	"github.com/everything-dies/mechanization-takes-command/factory"
	"github.com/everything-dies/mechanization-takes-command/platform"
)

type Tier struct {
	Weekday      int32 `json:"weekday"`
	SurchargeBps int32 `json:"surchargeBps"`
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
		if t.Weekday < 0 || t.Weekday > 6 {
			return platform.FieldError{Field: "tiers.weekday", Message: "must be between 0 and 6"}
		}
		if t.SurchargeBps < 0 || t.SurchargeBps > 10000 {
			return platform.FieldError{Field: "tiers.surchargeBps", Message: "must be between 0 and 10000"}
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
	row := tables.WeekendRule{
		ID:     id,
		Name:   input.Name,
		Active: active,
	}
	row.UpdatedAt.Time, row.UpdatedAt.Valid = env.Clock.Now(), true
	stored, err := tables.WeekendRules.Put(ctx, env.Tx, row, platform.Absent)
	if err != nil {
		return Output{}, err
	}
	tiers := make([]Tier, 0, len(input.Tiers))
	for _, t := range input.Tiers {
		tier := tables.WeekendRuleTier{
			ID:           env.NewID(),
			RuleID:       stored.ID,
			Weekday:      t.Weekday,
			SurchargeBps: t.SurchargeBps,
		}
		if _, err := tables.WeekendRuleTiers.Put(ctx, env.Tx, tier, platform.Absent); err != nil {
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
	return factory.Change{Subject: "weekend_rules/" + output.ID}
}
