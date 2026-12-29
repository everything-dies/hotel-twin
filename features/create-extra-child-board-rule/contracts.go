// Package createextrachildboardrule implements create extra child board rule.
package createextrachildboardrule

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

func Validate(input Input) error                   { return input.Validate() }
func Authorize(_ platform.Identity, _ Input) error { return nil }

func Steps(ctx context.Context, env factory.Env, input Input) (Output, error) {
	id := env.NewID()
	active := true
	if input.Active != nil {
		active = *input.Active
	}
	row := tables.ExtraChildBoardRule{
		ID:       id,
		Name:     input.Name,
		FeeCents: input.FeeCents,
		Active:   active,
	}
	row.UpdatedAt.Time, row.UpdatedAt.Valid = env.Clock.Now(), true
	stored, err := tables.ExtraChildBoardRules.Put(ctx, env.Tx, row, platform.Absent)
	if err != nil {
		return Output{}, err
	}
	waivers := make([]Waiver, 0, len(input.Waivers))
	for _, w := range input.Waivers {
		waiver := tables.ExtraChildBoardWaiver{
			ID:         env.NewID(),
			RuleID:     stored.ID,
			ChildAgeID: w.ChildAgeID,
			Waived:     w.Waived,
		}
		if _, err := tables.ExtraChildBoardWaivers.Put(ctx, env.Tx, waiver, platform.Absent); err != nil {
			return Output{}, err
		}
		waivers = append(waivers, w)
	}
	return Output{
		ID:       stored.ID,
		Name:     stored.Name,
		FeeCents: stored.FeeCents,
		Active:   stored.Active,
		Waivers:  waivers,
	}, nil
}

func Audit(_ Input, output Output) factory.Change {
	return factory.Change{Subject: "extra_child_board_rules/" + output.ID}
}
