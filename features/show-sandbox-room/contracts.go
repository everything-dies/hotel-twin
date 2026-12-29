// Package showsandboxroom implements sandbox room listing.
package showsandboxroom

import (
	"context"

	"example.com/hotel-twin/store/tables"
	"github.com/everything-dies/mechanization-takes-command/factory"
	"github.com/everything-dies/mechanization-takes-command/platform"
	"github.com/everything-dies/mechanization-takes-command/store"
)

type Input struct{}
type RoomItem struct {
	ID        string `json:"id"`
	RoomCode  string `json:"roomCode"`
	RoomClass string `json:"roomClass"`
}
type Output struct {
	Rooms []RoomItem `json:"rooms"`
}

func Validate(_ Input) error                       { return nil }
func Authorize(_ platform.Identity, _ Input) error { return nil }

func Steps(ctx context.Context, env factory.Env, _ Input) (Output, error) {
	rows, err := tables.SandboxRooms.Find(ctx, env.Tx, store.All[tables.SandboxRoom]())
	if err != nil {
		return Output{}, err
	}
	items := make([]RoomItem, len(rows))
	for i, r := range rows {
		items[i] = RoomItem{ID: r.ID, RoomCode: r.RoomCode, RoomClass: r.RoomClass}
	}
	return Output{Rooms: items}, nil
}
