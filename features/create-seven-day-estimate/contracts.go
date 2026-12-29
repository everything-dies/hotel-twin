// Package createtsevendayestimate implements create seven day estimate.
package createtsevendayestimate

import (
	"context"

	"example.com/hotel-twin/store/tables"
	"github.com/everything-dies/mechanization-takes-command/factory"
	"github.com/everything-dies/mechanization-takes-command/platform"
)

type Input struct {
	HorizonCents int64 `json:"horizonCents"`
}

type Output struct {
	ID           string `json:"id"`
	HorizonCents int64  `json:"horizonCents"`
}

func (input Input) Validate() error {
	if input.HorizonCents < 0 {
		return platform.FieldError{Field: "horizonCents", Message: "must be nonnegative"}
	}
	return nil
}

func Validate(input Input) error                   { return input.Validate() }
func Authorize(_ platform.Identity, _ Input) error { return nil }

func Steps(ctx context.Context, env factory.Env, input Input) (Output, error) {
	row := tables.SevenDayEstimate{
		ID:           "initial",
		HorizonCents: input.HorizonCents,
	}
	row.CreatedAt.Time, row.CreatedAt.Valid = env.Clock.Now(), true
	stored, err := tables.SevenDayEstimates.Put(ctx, env.Tx, row, platform.Absent)
	if err != nil {
		return Output{}, err
	}
	return Output{
		ID:           stored.ID,
		HorizonCents: stored.HorizonCents,
	}, nil
}

func Audit(_ Input, output Output) factory.Change {
	return factory.Change{Subject: "seven_day_estimates/" + output.ID}
}
