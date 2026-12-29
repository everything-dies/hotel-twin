// Package rebuildroomclassupgraderanks implements rebuild room class upgrade ranks.
package rebuildroomclassupgraderanks

import (
	"context"

	"example.com/hotel-twin/app"
	quote "example.com/hotel-twin/services/quote-engine/client"
	"github.com/everything-dies/mechanization-takes-command/platform"
)

type Input struct {
	Brand   string                              `json:"-" path:"brand"`
	Payload quote.RebuildUpgradeRanksReqPayload `json:"payload"`
}
type Output struct{}

func Validate(_ Input) error                   { return nil }
func Authorize(platform.Identity, Input) error { return nil }

func Ask(ctx context.Context, services app.Services, input Input) (Output, error) {
	if services.QuoteEngine == nil {
		return Output{}, platform.ErrUnavailable
	}
	res, err := services.QuoteEngine.RebuildUpgradeRanks(ctx, &quote.RebuildUpgradeRanksReq{Tenant: input.Brand, Payload: input.Payload})
	if err != nil {
		return Output{}, err
	}
	if _, ok := res.(*quote.RebuildUpgradeRanksNoContent); !ok {
		return Output{}, platform.ErrUnavailable
	}
	return Output{}, nil
}
