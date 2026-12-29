// Package showbreakfastboardrule implements show breakfast board rule.
package showbreakfastboardrule

import (
	"context"

	"example.com/hotel-twin/store/tables"
	"github.com/everything-dies/mechanization-takes-command/factory"
	"github.com/everything-dies/mechanization-takes-command/platform"
)

type Input struct{}
type Resource = tables.BreakfastBoardRule

type Output struct {
	ID       string `json:"id"`
	Name     string `json:"name"`
	FeeCents int64  `json:"feeCents"`
	Active   bool   `json:"active"`
}

func Validate(_ Input) error                                   { return nil }
func Authorize(_ platform.Identity, _ Resource, _ Input) error { return nil }

func Steps(_ context.Context, _ factory.Env, row Resource, _ Input) (Output, error) {
	if !row.Active {
		return Output{}, platform.ErrNotFound
	}
	return Output{
		ID:       row.ID,
		Name:     row.Name,
		FeeCents: row.FeeCents,
		Active:   row.Active,
	}, nil
}
