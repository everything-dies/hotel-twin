// Package roomclassupgraderoomclassexclusions lists room class exclusions for an upgrade.
package roomclassupgraderoomclassexclusions

import (
	"context"
	"strings"

	"example.com/hotel-twin/store/tables"
	"github.com/everything-dies/mechanization-takes-command/factory"
	"github.com/everything-dies/mechanization-takes-command/platform"
)

type Input struct {
	ID string `json:"-" path:"id"`
}

type Item struct {
	ID          string `json:"id"`
	UpgradeID   string `json:"upgradeId"`
	ExclusionID string `json:"exclusionId"`
	Name        string `json:"name,omitempty"`
}

type Output struct {
	Items     []Item `json:"items"`
	Truncated bool   `json:"truncated"`
}

func Validate(input Input) error {
	if strings.TrimSpace(input.ID) == "" {
		return platform.FieldError{Field: "id", Message: "is required"}
	}
	return nil
}

func Authorize(platform.Identity, Input) error { return nil }

func Steps(ctx context.Context, env factory.Env, input Input) (Output, error) {
	if _, err := tables.RoomClassUpgrades.Get(ctx, env.Tx, input.ID); err != nil {
		return Output{}, err
	}
	c := tables.RoomClassUpgradeRoomExclusions.C
	rows, err := tables.RoomClassUpgradeRoomExclusions.Find(ctx, env.Tx, c.UpgradeID.Is(input.ID), c.ID.Up())
	if err != nil {
		return Output{}, err
	}
	truncated := len(rows) > 200
	if truncated {
		rows = rows[:200]
	}
	items := make([]Item, len(rows))
	for i, r := range rows {
		name := ""
		if excl, err := tables.RoomClassExclusions.Get(ctx, env.Tx, r.ExclusionID); err == nil {
			name = excl.Name
		}
		items[i] = Item{
			ID:          r.ID,
			UpgradeID:   r.UpgradeID,
			ExclusionID: r.ExclusionID,
			Name:        name,
		}
	}
	return Output{Items: items, Truncated: truncated}, nil
}
