// Package quotepreviewforecast implements quote preview forecast.
package quotepreviewforecast

import (
	"context"

	"example.com/hotel-twin/app"
	quote "example.com/hotel-twin/services/quote-engine/client"
	"github.com/everything-dies/mechanization-takes-command/platform"
)

type Input struct {
	Brand string `json:"-" path:"brand"`
}
type Output = quote.Quote

func Validate(_ Input) error                   { return nil }
func Authorize(platform.Identity, Input) error { return nil }

func Ask(ctx context.Context, services app.Services, input Input) (Output, error) {
	if services.QuoteEngine == nil {
		return Output{}, platform.ErrUnavailable
	}
	res, err := services.QuoteEngine.PreviewForecast(ctx, quote.PreviewForecastParams{Tenant: input.Brand})
	if err != nil {
		return Output{}, err
	}
	result, ok := res.(*quote.Quote)
	if !ok {
		return Output{}, platform.ErrUnavailable
	}
	return *result, nil
}
