// Package createsandboxseason implements sandbox season creation.
package createsandboxseason

import (
	"context"

	"example.com/hotel-twin/store/tables"
	"github.com/everything-dies/mechanization-takes-command/factory"
	"github.com/everything-dies/mechanization-takes-command/platform"
)

type Input struct {
	Code   string `json:"code"`
	Name   string `json:"name"`
	Active bool   `json:"active"`
}
type Output struct {
	ID string `json:"id"`
}

func Validate(_ Input) error                       { return nil }
func Authorize(_ platform.Identity, _ Input) error { return nil }

func Steps(ctx context.Context, env factory.Env, input Input) (Output, error) {
	id := env.NewID()
	season := tables.Season{
		ID:      id,
		Version: 1,
		Code:    input.Code,
		Name:    input.Name,
		Active:  input.Active,
	}
	season.UpdatedAt.Time, season.UpdatedAt.Valid = env.Clock.Now(), true
	if _, err := tables.Seasons.Put(ctx, env.Tx, season, platform.Absent); err != nil {
		return Output{}, err
	}
	return Output{ID: id}, nil
}
