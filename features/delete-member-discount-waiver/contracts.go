// Package deletememberdiscountwaiver implements delete member discount waiver.
package deletememberdiscountwaiver

import (
	"context"

	"example.com/hotel-twin/store/tables"
	"github.com/everything-dies/mechanization-takes-command/factory"
	"github.com/everything-dies/mechanization-takes-command/platform"
)

type Input struct{}
type Resource = tables.MemberDiscountWaiver
type Output struct {
	ID string `json:"id"`
}

func Validate(_ Input) error                                   { return nil }
func Authorize(_ platform.Identity, _ Resource, _ Input) error { return nil }

func Steps(ctx context.Context, env factory.Env, row Resource, _ Input) (Output, error) {
	if err := tables.MemberDiscountWaivers.Delete(ctx, env.Tx, row.ID); err != nil {
		return Output{}, err
	}
	return Output{ID: row.ID}, nil
}

func Audit(_ Input, output Output) factory.Change {
	return factory.Change{Subject: "member_discount_waivers/" + output.ID}
}
