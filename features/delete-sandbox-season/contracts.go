// Package deletesandboxseason implements sandbox season deletion.
package deletesandboxseason

import (
	"context"

	"example.com/hotel-twin/store/tables"
	"github.com/everything-dies/mechanization-takes-command/factory"
	"github.com/everything-dies/mechanization-takes-command/platform"
	"github.com/everything-dies/mechanization-takes-command/store"
)

type Input struct {
	Code string `json:"code" query:"code"`
}
type Output struct {
	Deleted bool `json:"deleted"`
}

func Validate(_ Input) error                       { return nil }
func Authorize(_ platform.Identity, _ Input) error { return nil }

func Steps(ctx context.Context, env factory.Env, input Input) (Output, error) {
	filter := store.All[tables.Season]()
	if input.Code != "" {
		filter = tables.Seasons.C.Code.Is(input.Code)
	}
	seasons, err := tables.Seasons.Find(ctx, env.Tx, filter)
	if err != nil {
		return Output{}, err
	}
	for _, s := range seasons {
		if err := tables.Seasons.Delete(ctx, env.Tx, s.ID); err != nil {
			return Output{}, err
		}
	}
	return Output{Deleted: true}, nil
}
