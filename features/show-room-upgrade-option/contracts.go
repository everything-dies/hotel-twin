// Package showroomupgradeoption implements show room upgrade option.
package showroomupgradeoption

import (
	"context"

	"example.com/hotel-twin/store/tables"
	"github.com/everything-dies/mechanization-takes-command/factory"
	"github.com/everything-dies/mechanization-takes-command/platform"
)

type Input struct{}
type Resource = tables.RoomUpgradeOption

type Output struct {
	ID               string `json:"id"`
	Code             string `json:"code"`
	Position         int64  `json:"position"`
	BoardCents       int64  `json:"boardCents"`
	ChildDiscountBps int32  `json:"childDiscountBps"`
}

func Validate(_ Input) error                                   { return nil }
func Authorize(_ platform.Identity, _ Resource, _ Input) error { return nil }

func Steps(_ context.Context, _ factory.Env, row Resource, _ Input) (Output, error) {
	return Output{
		ID:               row.ID,
		Code:             row.Code,
		Position:         row.Position,
		BoardCents:       row.BoardCents,
		ChildDiscountBps: row.ChildDiscountBps,
	}, nil
}
