// Package showplanchangerequests implements show plan change requests.
package showplanchangerequests

import (
	"context"

	"example.com/hotel-twin/store/tables"
	"github.com/everything-dies/mechanization-takes-command/factory"
	"github.com/everything-dies/mechanization-takes-command/platform"
	"github.com/everything-dies/mechanization-takes-command/store"
)

type Input struct{}
type Resource = tables.Plan

type Output struct {
	ID      string `json:"id"`
	PlanID  string `json:"planId"`
	Summary string `json:"summary"`
	Status  string `json:"status"`
}

func Validate(_ Input) error                                   { return nil }
func Authorize(_ platform.Identity, _ Resource, _ Input) error { return nil }

func Steps(ctx context.Context, env factory.Env, row Resource, _ Input) (Output, error) {
	var found *tables.PlanChangeRequest
	err := tables.PlanChangeRequests.Each(ctx, env.Tx, store.All(tables.PlanChangeRequests.C.PlanID.Is(row.ID)), func(req tables.PlanChangeRequest) bool {
		found = &req
		return false
	})
	if err != nil {
		return Output{}, err
	}
	if found == nil {
		return Output{}, platform.ErrNotFound
	}
	return Output{
		ID:      found.ID,
		PlanID:  found.PlanID,
		Summary: found.Summary,
		Status:  found.Status,
	}, nil
}
