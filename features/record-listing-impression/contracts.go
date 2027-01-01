// Package recordlistingimpression provides contracts.
package recordlistingimpression

import (
	"context"

	"example.com/hotel-twin/app"
	"github.com/everything-dies/mechanization-takes-command/platform"
)

type Input struct {
	Brand     string `json:"-" path:"brand"`
	ListingID string `json:"listingId"`
	Views     int64  `json:"views"`
}

type Output struct {
	Accepted bool `json:"accepted"`
}

func Validate(input Input) error {
	if input.ListingID == "" {
		return platform.FieldError{Field: "listingId", Message: "ListingID is required"}
	}
	if input.Views <= 0 {
		return platform.FieldError{Field: "views", Message: "Views must be positive"}
	}
	return nil
}

func Authorize(caller platform.Identity, input Input) error {
	return nil
}

func Ask(ctx context.Context, services app.Services, input Input) (Output, error) {
	if services.ListingImpressions == nil {
		return Output{}, platform.ErrUnavailable
	}
	err := services.ListingImpressions.Record(ctx, input.Brand, input.ListingID, input.Views)
	if err != nil {
		return Output{}, err
	}
	return Output{Accepted: true}, nil
}
