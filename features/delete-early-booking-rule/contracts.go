// Package deleteearlybookingrule implements delete early booking rule.
package deleteearlybookingrule

import (
	"context"

	"example.com/hotel-twin/lib/policy"
	"example.com/hotel-twin/store/tables"
	"github.com/everything-dies/mechanization-takes-command/factory"
	"github.com/everything-dies/mechanization-takes-command/platform"
)

type Input struct{}
type Resource = tables.EarlyBookingRule
type Output struct {
	ID string `json:"id"`
}

func Validate(_ Input) error                                   { return nil }
func Authorize(_ platform.Identity, _ Resource, _ Input) error { return nil }

func Steps(ctx context.Context, env factory.Env, row Resource, _ Input) (Output, error) {
	if err := policy.CheckRuleUnused(ctx, env.Tx, "early-booking-rule", row.ID, "early booking rule is in use by plans"); err != nil {
		return Output{}, err
	}
	if err := tables.EarlyBookingRules.Delete(ctx, env.Tx, row.ID); err != nil {
		return Output{}, err
	}
	return Output{ID: row.ID}, nil
}

func Audit(_ Input, output Output) factory.Change {
	return factory.Change{Subject: "early_booking_rules/" + output.ID}
}
