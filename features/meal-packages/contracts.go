// Package mealpackages implements meal packages.
package mealpackages

import (
	"context"
	"encoding/json"
	"strings"

	"example.com/hotel-twin/app"
	engine "example.com/hotel-twin/services/meal-package-engine/client"
	"example.com/hotel-twin/store/tables"
	"github.com/everything-dies/mechanization-takes-command/factory"
	"github.com/everything-dies/mechanization-takes-command/platform"
)

type Input struct {
	PlanID string `json:"-" path:"planId"`
}

type State struct {
	Tenant string `json:"tenant"`
	PlanID string `json:"planId"`
	RunID  string `json:"runId"`
	JobID  string `json:"jobId,omitempty"`
}

type Result struct {
	Payload json.RawMessage `json:"resultPayload"`
}

func Validate(input Input) error {
	if strings.TrimSpace(input.PlanID) == "" {
		return platform.FieldError{Field: "planId", Message: "is required"}
	}
	return nil
}

func Authorize(platform.Identity, Input) error { return nil }
func Same(input Input) any                     { return input.PlanID }

func Begin(_ context.Context, env factory.Env, id string, input Input) (State, error) {
	return State{Tenant: env.Caller.Tenant, PlanID: input.PlanID, RunID: id}, nil
}

func Dispatch(ctx context.Context, services app.Services, key string, state *State) error {
	if services.MealPackageEngine == nil {
		return platform.ErrUnavailable
	}
	response, err := services.MealPackageEngine.StartMealPackageRun(ctx, &engine.StartMealPackageRunReq{
		Tenant: state.Tenant, PlanId: state.PlanID,
	}, engine.StartMealPackageRunParams{IdempotencyKey: key})
	if err != nil {
		return err
	}
	job, ok := response.(*engine.StartMealPackageRunAccepted)
	if !ok || job.JobId == "" {
		return platform.ErrUnavailable
	}
	state.JobID = job.JobId
	return nil
}

func Poll(ctx context.Context, services app.Services, state State) (factory.PollOutcome[Result], error) {
	var outcome factory.PollOutcome[Result]
	if services.MealPackageEngine == nil {
		return outcome, platform.ErrUnavailable
	}
	response, err := services.MealPackageEngine.PollMealPackageRun(ctx, engine.PollMealPackageRunParams{JobId: state.JobID})
	if err != nil {
		return outcome, err
	}
	result, ok := response.(*engine.Result)
	if !ok {
		return outcome, platform.ErrUnavailable
	}
	switch result.Status {
	case "pending", "running":
		outcome.Status = factory.PollPending
	case "done", "completed":
		payload, ok := result.ResultPayload.Get()
		if !ok {
			return outcome, platform.ErrUnavailable
		}
		outcome.Status = factory.PollDone
		outcome.Result.Payload, err = json.Marshal(payload)
	case "failed":
		outcome.Status, outcome.Reason = factory.PollFailed, "meal_package_failed"
	default:
		return outcome, platform.ErrUnavailable
	}
	return outcome, err
}

func Apply(ctx context.Context, env factory.Env, state State, result Result) error {
	row := tables.MealPackageRun{ID: state.RunID, PlanID: state.PlanID, Status: "completed", Enrolled: true, ResultPayload: result.Payload}
	row.UpdatedAt.Time, row.UpdatedAt.Valid = env.Clock.Now(), true
	_, err := tables.MealPackageRuns.Put(ctx, env.Tx, row, platform.Absent)
	return err
}

func Audit(state State, _ Result) factory.Change {
	return factory.Change{Subject: "plans/" + state.PlanID, Detail: map[string]any{"runId": state.RunID}}
}
