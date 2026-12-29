// Package publishfranchisedraftrevisions holds the decisions of the feature publish-franchise-draft-revisions. The build calls them (see REFERENCE.md).
// Fill in every function, and keep the signatures.
package publishfranchisedraftrevisions

import (
	"context"

	"github.com/everything-dies/mechanization-takes-command/factory"
	"github.com/everything-dies/mechanization-takes-command/platform"
)

// Input is the request: its JSON body, and its path and query parameters (tags path:"name" and query:"name").
type Input struct{}

// Output is the empty result of a process.
type Output struct{}

// Validate returns a platform.FieldError for the first wrong argument. The build answers 400.
func Validate(input Input) error {
	return nil
}

// Authorize returns factory.Forbidden when the caller may not do this. The build answers 403.
func Authorize(caller platform.Identity, input Input) error {
	return nil
}

// Parse turns the bounded upload into input fields before Validate and outside the transaction.
func Parse(file factory.File, input *Input) error {
	return nil
}

// Process runs once per enabled city in a separate city transaction.
func Process(ctx context.Context, env factory.Env, input Input) error {
	return nil
}

// Audit describes the change from the values already available to the work.
func Audit(input Input, output Output) factory.Change {
	return factory.Change{}
}
