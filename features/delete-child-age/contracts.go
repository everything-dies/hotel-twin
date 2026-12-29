// Package deletechildage implements delete child age.
package deletechildage

import (
	"context"

	"example.com/hotel-twin/store/tables"
	"github.com/everything-dies/mechanization-takes-command/factory"
	"github.com/everything-dies/mechanization-takes-command/platform"
)

type Input struct{}
type Resource = tables.ChildAge
type Output struct {
	ID string `json:"id"`
}

func Validate(_ Input) error                                   { return nil }
func Authorize(_ platform.Identity, _ Resource, _ Input) error { return nil }

func Steps(ctx context.Context, env factory.Env, row Resource, _ Input) (Output, error) {
	c := tables.ExtraChildBoardWaivers.C
	count, err := tables.ExtraChildBoardWaivers.Count(ctx, env.Tx, c.ChildAgeID.Is(row.ID))
	if err != nil {
		return Output{}, err
	}
	if count > 0 {
		return Output{}, factory.Conflict("child age is used by extra child board waivers")
	}
	if err := tables.ChildAges.Delete(ctx, env.Tx, row.ID); err != nil {
		return Output{}, err
	}
	return Output{ID: row.ID}, nil
}

func Audit(_ Input, output Output) factory.Change {
	return factory.Change{Subject: "child_ages/" + output.ID}
}
