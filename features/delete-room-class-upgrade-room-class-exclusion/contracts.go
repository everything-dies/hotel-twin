// Package deleteroomclassupgraderoomclassexclusion implements delete room class upgrade room class exclusion.
package deleteroomclassupgraderoomclassexclusion

import (
	"context"
	"strings"

	"example.com/hotel-twin/store/tables"
	"github.com/everything-dies/mechanization-takes-command/factory"
	"github.com/everything-dies/mechanization-takes-command/platform"
	"github.com/everything-dies/mechanization-takes-command/store"
)

type Input struct {
	ID          string `json:"-" path:"id"`
	ExclusionID string `json:"-" path:"exclusionId"`
}

type Output struct {
	ID string `json:"id"`
}

func Validate(input Input) error {
	if strings.TrimSpace(input.ID) == "" {
		return platform.FieldError{Field: "id", Message: "is required"}
	}
	if strings.TrimSpace(input.ExclusionID) == "" {
		return platform.FieldError{Field: "exclusionId", Message: "is required"}
	}
	return nil
}

func Authorize(platform.Identity, Input) error { return nil }

func Steps(ctx context.Context, env factory.Env, input Input) (Output, error) {
	if _, err := tables.RoomClassUpgrades.Get(ctx, env.Tx, input.ID); err != nil {
		return Output{}, err
	}
	c := tables.RoomClassUpgradeRoomExclusions.C
	filter := store.All(
		c.UpgradeID.Is(input.ID),
		store.Either(c.ExclusionID.Is(input.ExclusionID), c.ID.Is(input.ExclusionID)),
	)
	rows, err := tables.RoomClassUpgradeRoomExclusions.Find(ctx, env.Tx, filter)
	if err != nil {
		return Output{}, err
	}
	if len(rows) == 0 {
		return Output{}, platform.ErrNotFound
	}
	if err := tables.RoomClassUpgradeRoomExclusions.Delete(ctx, env.Tx, rows[0].ID); err != nil {
		return Output{}, err
	}
	return Output{ID: rows[0].ID}, nil
}

func Audit(_ Input, output Output) factory.Change {
	return factory.Change{Subject: "room_class_upgrade_room_exclusions/" + output.ID}
}
