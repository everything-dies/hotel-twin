// Package changeforecast holds the decisions of the feature change-forecast. The build calls them (see REFERENCE.md).
// Fill in every function, and keep the signatures.
package changeforecast

import (
	"context"

	"example.com/hotel-twin/store/tables"
	"github.com/everything-dies/mechanization-takes-command/factory"
	"github.com/everything-dies/mechanization-takes-command/platform"
)

// Input is the request: its JSON body, and its path and query parameters (tags path:"name" and query:"name").
type Input struct{}

// Output is the answer.
type Output struct{}

// Resource is the stored row of forecasts the request acts on.
type Resource = tables.Forecast

// Validate returns a platform.FieldError for the first wrong argument. The build answers 400.
func Validate(input Input) error {
	return nil
}

// Authorize returns factory.Forbidden when the caller may not do this to this resource. The build answers 403. Another tenant's resource is never found: 404.
func Authorize(caller platform.Identity, resource Resource, input Input) error {
	return nil
}

// Apply returns the resource after the change, and the answer. The build checks If-Match first (412 when stale) and writes the resource with its version.
func Apply(ctx context.Context, env factory.Env, resource Resource, input Input) (Resource, Output, error) {
	return resource, Output{}, nil
}
