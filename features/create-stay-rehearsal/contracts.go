// Package createstayrehearsal implements stay rehearsal creation.
package createstayrehearsal

import (
	"context"
	"time"

	"example.com/hotel-twin/store/tables"
	"github.com/everything-dies/mechanization-takes-command/factory"
	"github.com/everything-dies/mechanization-takes-command/platform"
)

type Input struct {
	Label   string `json:"label"`
	CheckIn string `json:"checkIn"`
	Nights  int32  `json:"nights"`
	Payload []byte `json:"payload"`
}
type Output struct {
	ID string `json:"id"`
}

func Validate(_ Input) error                       { return nil }
func Authorize(_ platform.Identity, _ Input) error { return nil }

func Steps(ctx context.Context, env factory.Env, input Input) (Output, error) {
	id := env.NewID()
	payload := input.Payload
	if len(payload) == 0 {
		payload = []byte("{}")
	}
	row := tables.StayRehearsal{
		Tenant:  env.Caller.Tenant,
		ID:      id,
		Version: 1,
		Label:   input.Label,
		Nights:  input.Nights,
		Payload: payload,
	}
	row.UpdatedAt.Time, row.UpdatedAt.Valid = env.Clock.Now(), true
	if input.CheckIn != "" {
		if t, err := time.Parse("2006-01-02", input.CheckIn); err == nil {
			row.CheckIn.Time, row.CheckIn.Valid = t, true
		}
	}
	if !row.CheckIn.Valid {
		row.CheckIn.Time, row.CheckIn.Valid = env.Clock.Now(), true
	}
	if _, err := tables.StayRehearsals.Put(ctx, env.Tx, row, platform.Absent); err != nil {
		return Output{}, err
	}
	return Output{ID: id}, nil
}
