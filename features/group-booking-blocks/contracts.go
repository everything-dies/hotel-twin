// Package groupbookingblocks records signed availability files and announces completion.
package groupbookingblocks

import (
	"context"
	"encoding/json"
	"strings"

	"example.com/hotel-twin/store/tables"
	"github.com/everything-dies/mechanization-takes-command/factory"
	"github.com/everything-dies/mechanization-takes-command/platform"
)

type Input struct {
	PlanID string `path:"p" json:"-"`
}

type State struct {
	PlanID string `json:"planId"`
	RunID  string `json:"runId"`
}

type Callback = factory.StoredFile
type Result struct {
	BlockID string `json:"blockId"`
}

func Validate(Input) error                     { return nil }
func Authorize(platform.Identity, Input) error { return nil }
func Same(input Input) any                     { return input.PlanID }

func Begin(ctx context.Context, env factory.Env, id string, input Input) (State, error) {
	_, err := tables.Plans.Get(ctx, env.Tx, input.PlanID)
	return State{PlanID: input.PlanID, RunID: id}, err
}

func CallbackRunID(body []byte) (string, error) {
	var request struct {
		RunID string `json:"runId"`
	}
	if json.Unmarshal(body, &request) != nil || strings.TrimSpace(request.RunID) == "" {
		return "", platform.FieldError{Field: "runId", Message: "a run ID is required"}
	}
	return request.RunID, nil
}

func Complete(ctx context.Context, env factory.Env, state State, callback Callback) (Result, error) {
	row := tables.GroupBookingBlock{ID: state.RunID, PlanID: state.PlanID, Status: "completed", ResultBucket: callback.Bucket, ResultObject: callback.Name}
	row.UpdatedAt.Time, row.UpdatedAt.Valid = env.Clock.Now(), true
	if _, err := tables.GroupBookingBlocks.Put(ctx, env.Tx, row, platform.Absent); err != nil {
		return Result{}, err
	}
	result := Result{BlockID: row.ID}
	return result, env.Publish("group-booking.completed", result)
}

func Audit(state State, _ Result) factory.Change {
	return factory.Change{Subject: "group_booking_blocks/" + state.RunID}
}
