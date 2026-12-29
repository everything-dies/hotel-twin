// Package createbreakfastboardrule implements create breakfast board rule.
package createbreakfastboardrule

import (
	"context"
	"strings"

	"example.com/hotel-twin/store/tables"
	"github.com/everything-dies/mechanization-takes-command/factory"
	"github.com/everything-dies/mechanization-takes-command/platform"
)

type Input struct {
	Name     string `json:"name"`
	FeeCents int64  `json:"feeCents"`
}

type Output struct {
	ID       string `json:"id"`
	Name     string `json:"name"`
	FeeCents int64  `json:"feeCents"`
	Active   bool   `json:"active"`
}

func (input Input) Validate() error {
	if strings.TrimSpace(input.Name) == "" {
		return platform.FieldError{Field: "name", Message: "is required"}
	}
	if input.FeeCents < 0 {
		return platform.FieldError{Field: "feeCents", Message: "must be nonnegative"}
	}
	return nil
}

func Validate(input Input) error                   { return input.Validate() }
func Authorize(_ platform.Identity, _ Input) error { return nil }

func Steps(ctx context.Context, env factory.Env, input Input) (Output, error) {
	row := tables.BreakfastBoardRule{
		ID:       env.NewID(),
		Name:     input.Name,
		FeeCents: input.FeeCents,
		Active:   true,
	}
	row.UpdatedAt.Time, row.UpdatedAt.Valid = env.Clock.Now(), true
	stored, err := tables.BreakfastBoardRules.Put(ctx, env.Tx, row, platform.Absent)
	if err != nil {
		return Output{}, err
	}
	return Output{
		ID:       stored.ID,
		Name:     stored.Name,
		FeeCents: stored.FeeCents,
		Active:   stored.Active,
	}, nil
}

func Audit(_ Input, output Output) factory.Change {
	return factory.Change{Subject: "breakfast_board_rules/" + output.ID}
}
