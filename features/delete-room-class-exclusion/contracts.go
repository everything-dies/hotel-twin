// Package deleteroomclassexclusion implements delete room class exclusion.
package deleteroomclassexclusion

import (
	"context"

	"example.com/hotel-twin/lib/policy"
	"example.com/hotel-twin/store/tables"
	"github.com/everything-dies/mechanization-takes-command/factory"
	"github.com/everything-dies/mechanization-takes-command/platform"
)

type Input struct{}
type Resource = tables.RoomClassExclusion
type Output struct {
	ID string `json:"id"`
}

func Validate(_ Input) error                                   { return nil }
func Authorize(_ platform.Identity, _ Resource, _ Input) error { return nil }

func Steps(ctx context.Context, env factory.Env, row Resource, _ Input) (Output, error) {
	if err := policy.CleanupRoomClassExclusionLinksAndTouchPlans(ctx, env, row.ID); err != nil {
		return Output{}, err
	}
	row.CurrentVersionID.Valid = false
	row.CurrentVersionID.String = ""
	row.UpdatedAt.Time, row.UpdatedAt.Valid = env.Clock.Now(), true
	if _, err := tables.RoomClassExclusions.Put(ctx, env.Tx, row, row.Version); err != nil {
		return Output{}, err
	}
	if err := tables.RoomClassExclusionVersions.DeleteWhere(ctx, env.Tx, tables.RoomClassExclusionVersions.C.ExclusionID.Is(row.ID)); err != nil {
		return Output{}, err
	}
	if err := tables.RoomClassExclusions.Delete(ctx, env.Tx, row.ID); err != nil {
		return Output{}, err
	}
	return Output{ID: row.ID}, nil
}

func Audit(_ Input, output Output) factory.Change {
	return factory.Change{Subject: "room_class_exclusions/" + output.ID}
}
