// Package seedsampleinventory implements sample inventory seeding.
package seedsampleinventory

import (
	"context"

	"example.com/hotel-twin/store/tables"
	"github.com/everything-dies/mechanization-takes-command/factory"
	"github.com/everything-dies/mechanization-takes-command/platform"
)

type Input struct {
	PeriodKey     string `json:"periodKey"`
	RoomClassCode string `json:"roomClassCode"`
	RoomsCount    int32  `json:"roomsCount"`
}
type Output struct {
	ID string `json:"id"`
}

func Validate(_ Input) error                       { return nil }
func Authorize(_ platform.Identity, _ Input) error { return nil }

func Steps(ctx context.Context, env factory.Env, input Input) (Output, error) {
	id := env.NewID()
	row := tables.SampleInventory{
		Tenant:        env.Caller.Tenant,
		ID:            id,
		Version:       1,
		PeriodKey:     input.PeriodKey,
		RoomClassCode: input.RoomClassCode,
		RoomsCount:    input.RoomsCount,
	}
	row.UpdatedAt.Time, row.UpdatedAt.Valid = env.Clock.Now(), true
	if _, err := tables.SampleInventories.Put(ctx, env.Tx, row, platform.Absent); err != nil {
		return Output{}, err
	}
	return Output{ID: id}, nil
}
