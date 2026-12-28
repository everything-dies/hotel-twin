// Package repairallotmentorder closes gaps and breaks ties in a brand's allotment order.
package repairallotmentorder

import (
	"context"

	"example.com/hotel-twin/store/tables"
	"github.com/everything-dies/mechanization-takes-command/factory"
	"github.com/everything-dies/mechanization-takes-command/platform"
)

type Input struct{}
type Output = struct{}

func Validate(Input) error                     { return nil }
func Authorize(platform.Identity, Input) error { return nil }

func Process(ctx context.Context, env factory.Env, _ Input) error {
	// The order revision triggers one ranked update under the worker's tenant role.
	order := tables.AllotmentOrder{ID: "order"}
	order.UpdatedAt.Time, order.UpdatedAt.Valid = env.Clock.Now(), true
	_, err := tables.AllotmentOrders.Put(ctx, env.Tx, order, platform.Any)
	return err
}

func Audit(Input, Output) factory.Change {
	return factory.Change{Subject: "allotments"}
}
