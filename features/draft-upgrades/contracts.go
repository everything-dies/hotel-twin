// Package draftupgrades gives a draft preview of upgrade plans without writing.
package draftupgrades

import (
	"context"
	"encoding/json"

	"example.com/hotel-twin/store/tables"
	"github.com/everything-dies/mechanization-takes-command/factory"
	"github.com/everything-dies/mechanization-takes-command/platform"
	"github.com/everything-dies/mechanization-takes-command/store"
)

type Input struct {
	PlanID string `json:"planId,omitempty"`
}

type Output struct {
	Draft    json.RawMessage `json:"draft"`
	Revision string          `json:"revision"`
}

func Validate(Input) error                     { return nil }
func Authorize(platform.Identity, Input) error { return nil }

func Steps(ctx context.Context, env factory.Env, _ Input) (Output, error) {
	c := tables.DraftRevisions.C
	revisions, err := tables.DraftRevisions.Find(ctx, env.Tx, store.All[tables.DraftRevision](), c.Position.Down())
	if err != nil {
		return Output{}, err
	}
	var draft json.RawMessage
	var revCode string
	if len(revisions) > 0 {
		draft = revisions[0].Payload
		revCode = revisions[0].RevisionCode
	} else {
		draft = json.RawMessage(`{"status":"draft","upgrades":[]}`)
		revCode = "draft-0"
	}
	return Output{Draft: draft, Revision: revCode}, nil
}
