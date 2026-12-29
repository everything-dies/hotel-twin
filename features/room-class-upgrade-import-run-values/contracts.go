// Package roomclassupgradeimportrunvalues provides distinct column values for room class upgrades.
package roomclassupgradeimportrunvalues

import (
	"context"

	"example.com/hotel-twin/store/tables"
	"github.com/everything-dies/mechanization-takes-command/factory"
	"github.com/everything-dies/mechanization-takes-command/platform"
	"github.com/everything-dies/mechanization-takes-command/store"
)

type Input struct {
	ID string `json:"-" path:"id"`
}

type Output struct {
	Values    []string `json:"values"`
	Truncated bool     `json:"truncated"`
}

func Validate(Input) error                     { return nil }
func Authorize(platform.Identity, Input) error { return nil }

func Steps(ctx context.Context, env factory.Env, input Input) (Output, error) {
	c := tables.RoomClassUpgradeRanks.C
	ranks, err := tables.RoomClassUpgradeRanks.Find(ctx, env.Tx, c.UpgradeID.Is(input.ID))
	if err != nil {
		return Output{}, err
	}
	seen := make(map[string]bool)
	var values []string
	for _, r := range ranks {
		if !seen[r.RoomClassCode] {
			seen[r.RoomClassCode] = true
			values = append(values, r.RoomClassCode)
		}
	}
	if len(values) == 0 {
		allRanks, err := tables.RoomClassUpgradeRanks.Find(ctx, env.Tx, store.All[tables.RoomClassUpgradeRank]())
		if err == nil {
			for _, r := range allRanks {
				if !seen[r.RoomClassCode] {
					seen[r.RoomClassCode] = true
					values = append(values, r.RoomClassCode)
				}
			}
		}
	}
	truncated := len(values) > 200
	if truncated {
		values = values[:200]
	}
	if values == nil {
		values = []string{}
	}
	return Output{Values: values, Truncated: truncated}, nil
}
