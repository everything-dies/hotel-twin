// Package createroomclassupgrade implements create room class upgrade.
package createroomclassupgrade

import (
	"context"
	"encoding/json"
	"strings"

	"example.com/hotel-twin/store/tables"
	"github.com/everything-dies/mechanization-takes-command/factory"
	"github.com/everything-dies/mechanization-takes-command/platform"
	"github.com/everything-dies/mechanization-takes-command/store"
)

type Input struct {
	Name  string   `json:"name"`
	Ranks []string `json:"ranks"`
}

type Output struct {
	ID       string `json:"id"`
	Position int64  `json:"position"`
	Input
}

func Validate(input Input) error {
	if strings.TrimSpace(input.Name) == "" {
		return platform.FieldError{Field: "name", Message: "is required"}
	}
	if len(input.Ranks) == 0 {
		return platform.FieldError{Field: "ranks", Message: "is required"}
	}
	seen := make(map[string]bool, len(input.Ranks))
	for _, code := range input.Ranks {
		if strings.TrimSpace(code) == "" || seen[code] {
			return platform.FieldError{Field: "ranks", Message: "requires distinct room class codes"}
		}
		seen[code] = true
	}
	return nil
}

func Authorize(platform.Identity, Input) error { return nil }

func Steps(ctx context.Context, env factory.Env, input Input) (Output, error) {
	upgrades := tables.RoomClassUpgrades
	row := tables.RoomClassUpgrade{ID: env.NewID(), Name: input.Name, Position: 1, Active: true}
	err := upgrades.Each(ctx, env.Tx, store.All[tables.RoomClassUpgrade](), func(last tables.RoomClassUpgrade) bool {
		row.Position = last.Position + 1
		return false
	}, upgrades.C.Position.Down())
	if err != nil {
		return Output{}, err
	}
	row.Payload, err = json.Marshal(input)
	if err != nil {
		return Output{}, err
	}
	row.UpdatedAt.Time, row.UpdatedAt.Valid = env.Clock.Now(), true
	if _, err = upgrades.Put(ctx, env.Tx, row, platform.Absent); err != nil {
		return Output{}, err
	}
	for i, code := range input.Ranks {
		rank := tables.RoomClassUpgradeRank{ID: env.NewID(), UpgradeID: row.ID, RankOrder: int32(i + 1), RoomClassCode: code, UpdatedAt: row.UpdatedAt}
		if _, err := tables.RoomClassUpgradeRanks.Put(ctx, env.Tx, rank, platform.Absent); err != nil {
			return Output{}, err
		}
	}
	output := Output{ID: row.ID, Position: row.Position, Input: input}
	return output, env.Publish("room-class-upgrade.v2-created", output)
}

func Audit(_ Input, output Output) factory.Change {
	return factory.Change{Subject: "room_class_upgrades/" + output.ID}
}
