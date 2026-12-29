// Package createsandboxroom implements sandbox room creation.
package createsandboxroom

import (
	"context"

	"example.com/hotel-twin/store/tables"
	"github.com/everything-dies/mechanization-takes-command/factory"
	"github.com/everything-dies/mechanization-takes-command/platform"
)

type Input struct {
	RoomCode  string `json:"roomCode"`
	RoomClass string `json:"roomClass"`
}
type Output struct {
	ID string `json:"id"`
}

func Validate(_ Input) error                       { return nil }
func Authorize(_ platform.Identity, _ Input) error { return nil }

func Steps(ctx context.Context, env factory.Env, input Input) (Output, error) {
	id := env.NewID()
	row := tables.SandboxRoom{
		Tenant:    env.Caller.Tenant,
		ID:        id,
		Version:   1,
		RoomCode:  input.RoomCode,
		RoomClass: input.RoomClass,
	}
	row.UpdatedAt.Time, row.UpdatedAt.Valid = env.Clock.Now(), true
	if _, err := tables.SandboxRooms.Put(ctx, env.Tx, row, platform.Absent); err != nil {
		return Output{}, err
	}
	return Output{ID: id}, nil
}
