// Package changebreakfastboardrule implements change breakfast board rule.
package changebreakfastboardrule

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

type Resource = tables.BreakfastBoardRule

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

func Validate(input Input) error                               { return input.Validate() }
func Authorize(_ platform.Identity, _ Resource, _ Input) error { return nil }

func Apply(_ context.Context, env factory.Env, row Resource, input Input) (Resource, Output, error) {
	if !row.Active {
		return row, Output{}, platform.ErrNotFound
	}
	row.Name = input.Name
	row.FeeCents = input.FeeCents
	row.UpdatedAt.Time, row.UpdatedAt.Valid = env.Clock.Now(), true
	return row, Output{
		ID:       row.ID,
		Name:     row.Name,
		FeeCents: row.FeeCents,
		Active:   row.Active,
	}, nil
}
