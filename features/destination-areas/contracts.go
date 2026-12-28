// Package destinationareas implements destination areas.
package destinationareas

import (
	"context"

	"example.com/hotel-twin/flags"
	"github.com/everything-dies/mechanization-takes-command/factory"
	"github.com/everything-dies/mechanization-takes-command/platform"
)

type Input struct{}
type Output struct {
	StayLengthBandsFromTable  bool `json:"stay-length-bands-from-table"`
	DestinationAreaPricing    bool `json:"destination-area-pricing"`
	GroupBookingBlocksEnabled bool `json:"group-booking-blocks-enabled"`
}

func Validate(_ Input) error                       { return nil }
func Authorize(_ platform.Identity, _ Input) error { return nil }

func Steps(_ context.Context, env factory.Env, _ Input) (Output, error) {
	return Output{
		StayLengthBandsFromTable:  env.Flags.On(flags.StayLengthBandsFromTable),
		DestinationAreaPricing:    env.Flags.On(flags.DestinationAreaPricing),
		GroupBookingBlocksEnabled: env.Flags.On(flags.GroupBookingBlocksEnabled),
	}, nil
}
