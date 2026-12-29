// Package changeplanv2 holds the decisions of the feature change-plan-v2. The build calls them (see REFERENCE.md).
// Fill in every function, and keep the signatures.
package changeplanv2

import (
	"context"

	"example.com/hotel-twin/app"
	"github.com/everything-dies/mechanization-takes-command/factory"
	"github.com/everything-dies/mechanization-takes-command/platform"
)

// Input is the request: its JSON body, and its path and query parameters (tags path:"name" and query:"name").
type Input struct{}

// State is what the saga's steps know and remember. It is stored after each step.
type State struct{}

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

// Same identifies equivalent requests from the same principal. An equivalent repeat returns the stored answer. A different request gets 422, and a different principal gets 409.
func Same(input Input) any {
	return input
}

// Begin returns the saga's first state.
func Begin(caller platform.Identity, input Input) State {
	return State{}
}

// StepSyncPlan is the step "sync-plan". Give key to the other service as the call's idempotency key. Write what later steps need into state.
func StepSyncPlan(ctx context.Context, services app.Services, key string, state *State) error {
	return nil
}

// UndoSyncPlan undoes the step "sync-plan" when a later step fails. key is the step's key.
func UndoSyncPlan(ctx context.Context, services app.Services, key string, state State) error {
	return nil
}

// Finish writes the result after the last step, in one transaction, and returns the answer. id is the saga's id. An error undoes every step.
func Finish(ctx context.Context, env factory.Env, id string, state State) (Output, error) {
	return Output{}, nil
}

// Audit describes the change from the values already available to the work.
func Audit(state State, output Output) factory.Change {
	return factory.Change{}
}
