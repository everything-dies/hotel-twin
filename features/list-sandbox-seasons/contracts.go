// Package listsandboxseasons implements sandbox seasons listing.
package listsandboxseasons

import (
	"context"

	"example.com/hotel-twin/store/tables"
	"github.com/everything-dies/mechanization-takes-command/factory"
	"github.com/everything-dies/mechanization-takes-command/platform"
	"github.com/everything-dies/mechanization-takes-command/store"
)

type Input struct{}
type SeasonItem struct {
	ID     string `json:"id"`
	Code   string `json:"code"`
	Name   string `json:"name"`
	Active bool   `json:"active"`
}
type Output struct {
	Seasons []SeasonItem `json:"seasons"`
}

func Validate(_ Input) error                       { return nil }
func Authorize(_ platform.Identity, _ Input) error { return nil }

func Steps(ctx context.Context, env factory.Env, _ Input) (Output, error) {
	rows, err := tables.Seasons.Find(ctx, env.Tx, store.All[tables.Season]())
	if err != nil {
		return Output{}, err
	}
	items := make([]SeasonItem, len(rows))
	for i, s := range rows {
		items[i] = SeasonItem{ID: s.ID, Code: s.Code, Name: s.Name, Active: s.Active}
	}
	return Output{Seasons: items}, nil
}
