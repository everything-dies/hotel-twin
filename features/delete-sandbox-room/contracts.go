// Package deletesandboxroom implements sandbox room deletion.
package deletesandboxroom

import (
	"context"

	"example.com/hotel-twin/store/tables"
	"github.com/everything-dies/mechanization-takes-command/factory"
	"github.com/everything-dies/mechanization-takes-command/platform"
	"github.com/everything-dies/mechanization-takes-command/store"
)

type Input struct {
	RoomCode string `json:"roomCode" query:"roomCode"`
}
type Output struct {
	Deleted bool `json:"deleted"`
}

func Validate(_ Input) error                       { return nil }
func Authorize(_ platform.Identity, _ Input) error { return nil }

func Steps(ctx context.Context, env factory.Env, input Input) (Output, error) {
	filter := store.All[tables.SandboxRoom]()
	if input.RoomCode != "" {
		filter = tables.SandboxRooms.C.RoomCode.Is(input.RoomCode)
	}
	rooms, err := tables.SandboxRooms.Find(ctx, env.Tx, filter)
	if err != nil {
		return Output{}, err
	}
	for _, r := range rooms {
		if err := tables.SandboxRooms.Delete(ctx, env.Tx, r.ID); err != nil {
			return Output{}, err
		}
	}
	return Output{Deleted: true}, nil
}
