// Package showroomclassupgrade implements show room class upgrade.
package showroomclassupgrade

import (
	"context"

	"example.com/hotel-twin/store/tables"
	"github.com/everything-dies/mechanization-takes-command/factory"
	"github.com/everything-dies/mechanization-takes-command/platform"
	"github.com/everything-dies/mechanization-takes-command/store"
)

type Input struct{}
type Resource = tables.RoomClassUpgrade

type Output struct {
	ID       string   `json:"id"`
	Name     string   `json:"name"`
	Position int64    `json:"position"`
	Active   bool     `json:"active"`
	Ranks    []string `json:"ranks"`
}

func Validate(_ Input) error                                   { return nil }
func Authorize(_ platform.Identity, _ Resource, _ Input) error { return nil }

func Steps(ctx context.Context, env factory.Env, row Resource, _ Input) (Output, error) {
	ranks := make([]string, 0)
	err := tables.RoomClassUpgradeRanks.Each(ctx, env.Tx, store.All(tables.RoomClassUpgradeRanks.C.UpgradeID.Is(row.ID)), func(r tables.RoomClassUpgradeRank) bool {
		ranks = append(ranks, r.RoomClassCode)
		return true
	}, tables.RoomClassUpgradeRanks.C.RankOrder.Up())
	if err != nil {
		return Output{}, err
	}
	return Output{
		ID:       row.ID,
		Name:     row.Name,
		Position: row.Position,
		Active:   row.Active,
		Ranks:    ranks,
	}, nil
}
