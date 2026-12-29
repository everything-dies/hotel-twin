// Package deletestayrehearsal implements stay rehearsal deletion.
package deletestayrehearsal

import (
	"context"

	"example.com/hotel-twin/store/tables"
	"github.com/everything-dies/mechanization-takes-command/factory"
	"github.com/everything-dies/mechanization-takes-command/platform"
)

type Input struct {
	ID string `json:"-" path:"p"`
}
type Output struct {
	Deleted bool `json:"deleted"`
}

func Validate(_ Input) error                       { return nil }
func Authorize(_ platform.Identity, _ Input) error { return nil }

func Steps(ctx context.Context, env factory.Env, input Input) (Output, error) {
	if err := tables.StayRehearsals.Delete(ctx, env.Tx, input.ID); err != nil {
		return Output{}, err
	}
	return Output{Deleted: true}, nil
}
