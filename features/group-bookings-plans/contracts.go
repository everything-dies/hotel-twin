// Package groupbookingsplans lists plans that have group booking blocks or runs.
package groupbookingsplans

import (
	"context"

	"example.com/hotel-twin/store/tables"
	"github.com/everything-dies/mechanization-takes-command/factory"
	"github.com/everything-dies/mechanization-takes-command/platform"
	"github.com/everything-dies/mechanization-takes-command/store"
)

type Input struct{}

type PlanItem struct {
	PlanID      string `json:"planId"`
	BlocksCount int    `json:"blocksCount"`
}

type Output struct {
	Plans     []PlanItem `json:"plans"`
	Truncated bool       `json:"truncated"`
}

func Validate(Input) error                     { return nil }
func Authorize(platform.Identity, Input) error { return nil }

func Steps(ctx context.Context, env factory.Env, _ Input) (Output, error) {
	c := tables.GroupBookingBlocks.C
	blocks, err := tables.GroupBookingBlocks.Find(ctx, env.Tx, store.All[tables.GroupBookingBlock](), c.ID.Up())
	if err != nil {
		return Output{}, err
	}
	truncated := len(blocks) > 200
	if truncated {
		blocks = blocks[:200]
	}
	planCounts := make(map[string]int)
	var planOrder []string
	for _, b := range blocks {
		if _, seen := planCounts[b.PlanID]; !seen {
			planOrder = append(planOrder, b.PlanID)
		}
		planCounts[b.PlanID]++
	}
	items := make([]PlanItem, len(planOrder))
	for i, pid := range planOrder {
		items[i] = PlanItem{PlanID: pid, BlocksCount: planCounts[pid]}
	}
	return Output{Plans: items, Truncated: truncated}, nil
}
