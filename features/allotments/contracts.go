// Package allotments guards an allotment while its request is outstanding.
package allotments

import (
	"context"
	"encoding/json"
	"strings"

	"example.com/hotel-twin/store/tables"
	"github.com/everything-dies/mechanization-takes-command/factory"
	"github.com/everything-dies/mechanization-takes-command/platform"
)

type Input struct {
	AllotmentID string `json:"allotmentId"`
	Mode        string `json:"mode"`
}

type State struct {
	RunID       string `json:"runId"`
	AllotmentID string `json:"allotmentId"`
	Mode        string `json:"mode"`
}

type Event struct {
	RunID   string          `json:"runId"`
	Payload json.RawMessage `json:"result"`
}

type Result struct {
	Payload json.RawMessage `json:"result"`
}

func Validate(input Input) error {
	if strings.TrimSpace(input.AllotmentID) == "" {
		return platform.FieldError{Field: "allotmentId", Message: "is required"}
	}
	return nil
}

func Authorize(platform.Identity, Input) error { return nil }
func Same(input Input) any                     { return input }
func GuardKey(input Input) string              { return input.AllotmentID }
func Correlate(event Event) string             { return event.RunID }

func Begin(ctx context.Context, env factory.Env, id string, input Input) (State, error) {
	item, err := tables.Allotments.Get(ctx, env.Tx, input.AllotmentID)
	if err != nil {
		return State{}, err
	}
	item.ActiveRunID.String, item.ActiveRunID.Valid = id, true
	item.UpdatedAt.Time = env.Clock.Now()
	if _, err := tables.Allotments.Put(ctx, env.Tx, item, item.Version); err != nil {
		return State{}, err
	}
	run := tables.AllotmentRun{ID: id, AllotmentID: item.ID, Mode: input.Mode, Status: "pending", UpdatedAt: item.UpdatedAt}
	if _, err := tables.AllotmentRuns.Put(ctx, env.Tx, run, platform.Absent); err != nil {
		return State{}, err
	}
	state := State{RunID: id, AllotmentID: item.ID, Mode: input.Mode}
	return state, env.Publish("allotment.requested", state)
}

func finish(ctx context.Context, env factory.Env, id, status string, payload json.RawMessage) error {
	run, err := tables.AllotmentRuns.Get(ctx, env.Tx, id)
	if err != nil {
		return err
	}
	run.Status, run.ResultPayload, run.UpdatedAt.Time = status, payload, env.Clock.Now()
	if _, err = tables.AllotmentRuns.Put(ctx, env.Tx, run, run.Version); err != nil {
		return err
	}
	item, err := tables.Allotments.Get(ctx, env.Tx, run.AllotmentID)
	if err != nil {
		return err
	}
	item.ActiveRunID.Valid = false
	item.UpdatedAt = run.UpdatedAt
	_, err = tables.Allotments.Put(ctx, env.Tx, item, item.Version)
	return err
}

func OnTerminal(ctx context.Context, env factory.Env, run platform.FlowRunSummary, _ State) error {
	return finish(ctx, env, run.ID, run.State, nil)
}

func Complete(ctx context.Context, env factory.Env, state State, event Event) (Result, error) {
	return Result{Payload: event.Payload}, finish(ctx, env, state.RunID, "completed", event.Payload)
}

func Audit(state State, _ Result) factory.Change {
	return factory.Change{Subject: "allotments/" + state.AllotmentID}
}
