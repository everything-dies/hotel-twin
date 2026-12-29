// Package deletebreakfastboardrule implements delete breakfast board rule.
package deletebreakfastboardrule

import (
	"context"

	"example.com/hotel-twin/lib/policy"
	"example.com/hotel-twin/store/tables"
	"github.com/everything-dies/mechanization-takes-command/factory"
	"github.com/everything-dies/mechanization-takes-command/platform"
)

type Input struct{}
type Resource = tables.BreakfastBoardRule
type Output struct {
	ID string `json:"id"`
}

func Validate(_ Input) error                                   { return nil }
func Authorize(_ platform.Identity, _ Resource, _ Input) error { return nil }

func Steps(ctx context.Context, env factory.Env, row Resource, _ Input) (Output, error) {
	if !row.Active {
		return Output{}, platform.ErrNotFound
	}
	if err := policy.CleanupRuleLinksAndTouchPlans(ctx, env, "breakfast-board-rule", row.ID); err != nil {
		return Output{}, err
	}
	row.Active = false
	row.UpdatedAt.Time, row.UpdatedAt.Valid = env.Clock.Now(), true
	if _, err := tables.BreakfastBoardRules.Put(ctx, env.Tx, row, row.Version); err != nil {
		return Output{}, err
	}
	return Output{ID: row.ID}, nil
}

func Audit(_ Input, output Output) factory.Change {
	return factory.Change{Subject: "breakfast_board_rules/" + output.ID}
}
