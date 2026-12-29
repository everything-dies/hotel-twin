// Package estimateboardamountv2 implements estimate board amount v2.
package estimateboardamountv2

import (
	"context"

	"example.com/hotel-twin/app"
	quote "example.com/hotel-twin/services/quote-engine/client"
	"github.com/everything-dies/mechanization-takes-command/platform"
)

type Input struct {
	Brand   string                                `json:"-" path:"brand"`
	Payload quote.EstimateBoardAmountV2ReqPayload `json:"payload"`
}
type Output = quote.Quote

func Validate(input Input) error {
	if input.Payload == nil {
		return platform.FieldError{Field: "payload", Message: "is required"}
	}
	return nil
}
func Authorize(platform.Identity, Input) error { return nil }

func Ask(ctx context.Context, services app.Services, input Input) (Output, error) {
	if services.QuoteEngine == nil {
		return Output{}, platform.ErrUnavailable
	}
	res, err := services.QuoteEngine.EstimateBoardAmountV2(ctx, &quote.EstimateBoardAmountV2Req{Tenant: input.Brand, Payload: input.Payload})
	if err != nil {
		return Output{}, err
	}
	result, ok := res.(*quote.Quote)
	if !ok {
		return Output{}, platform.ErrUnavailable
	}
	return *result, nil
}
