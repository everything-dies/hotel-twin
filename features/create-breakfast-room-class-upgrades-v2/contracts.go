// Package createbreakfastroomclassupgradesv2 holds the decisions of the feature create-breakfast-room-class-upgrades-v2. The build calls them (see REFERENCE.md).
// Fill in every function, and keep the signatures.
package createbreakfastroomclassupgradesv2

import (
	"context"

	"github.com/everything-dies/mechanization-takes-command/factory"
	"github.com/everything-dies/mechanization-takes-command/platform"
)

// Input is the request: its JSON body, and its path and query parameters (tags path:"name" and query:"name").
type Input struct{}

// Output is the answer.
type Output struct{}

// Validate returns a platform.FieldError for the first wrong argument. The build answers 400.
func Validate(input Input) error {
	return nil
}

// Authorize returns factory.Forbidden when the caller may not do this. The build answers 403.
func Authorize(caller platform.Identity, input Input) error {
	return nil
}

// Steps does the work in one transaction, and returns the answer. Everything it writes commits together, or none of it.
func Steps(ctx context.Context, env factory.Env, input Input) (Output, error) {
	return Output{}, nil
}

// Audit describes the change from the values already available to the work.
func Audit(input Input, output Output) factory.Change {
	return factory.Change{}
}
