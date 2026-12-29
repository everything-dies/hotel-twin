// Package changeextrachildboardrule implements change extra child board rule.
package changeextrachildboardrule

import (
	"context"
	"strings"

	"example.com/hotel-twin/store/tables"
	"github.com/everything-dies/mechanization-takes-command/factory"
	"github.com/everything-dies/mechanization-takes-command/platform"
)

type Waiver struct {
	ChildAgeID string `json:"childAgeId"`
	Waived     bool   `json:"waived"`
}

type Input struct {
	Name     string   `json:"name"`
	FeeCents int64    `json:"feeCents"`
	Active   *bool    `json:"active,omitempty"`
	Waivers  []Waiver `json:"waivers"`
}

type Resource = tables.ExtraChildBoardRule

type Output struct {
	ID       string   `json:"id"`
	Name     string   `json:"name"`
	FeeCents int64    `json:"feeCents"`
	Active   bool     `json:"active"`
	Waivers  []Waiver `json:"waivers"`
}

func (input Input) Validate() error {
	if strings.TrimSpace(input.Name) == "" {
		return platform.FieldError{Field: "name", Message: "is required"}
	}
	if input.FeeCents < 0 {
		return platform.FieldError{Field: "feeCents", Message: "must be nonnegative"}
	}
	for _, w := range input.Waivers {
		if strings.TrimSpace(w.ChildAgeID) == "" {
			return platform.FieldError{Field: "waivers.childAgeId", Message: "is required"}
		}
	}
	return nil
}

func Validate(input Input) error                               { return input.Validate() }
func Authorize(_ platform.Identity, _ Resource, _ Input) error { return nil }

func Apply(ctx context.Context, env factory.Env, row Resource, input Input) (Resource, Output, error) {
	row.Name = input.Name
	row.FeeCents = input.FeeCents
	if input.Active != nil {
		row.Active = *input.Active
	}
	row.UpdatedAt.Time, row.UpdatedAt.Valid = env.Clock.Now(), true

	if err := tables.ExtraChildBoardWaivers.DeleteWhere(ctx, env.Tx, tables.ExtraChildBoardWaivers.C.RuleID.Is(row.ID)); err != nil {
		return row, Output{}, err
	}
	waivers := make([]Waiver, 0, len(input.Waivers))
	for _, w := range input.Waivers {
		waiver := tables.ExtraChildBoardWaiver{
			ID:         env.NewID(),
			RuleID:     row.ID,
			ChildAgeID: w.ChildAgeID,
			Waived:     w.Waived,
		}
		if _, err := tables.ExtraChildBoardWaivers.Put(ctx, env.Tx, waiver, platform.Absent); err != nil {
			return row, Output{}, err
		}
		waivers = append(waivers, w)
	}
	return row, Output{
		ID:       row.ID,
		Name:     row.Name,
		FeeCents: row.FeeCents,
		Active:   row.Active,
		Waivers:  waivers,
	}, nil
}
