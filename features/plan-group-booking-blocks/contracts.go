// Package plangroupbookingblocks lists group booking blocks for a plan.
package plangroupbookingblocks

import (
	"context"
	"strings"

	"example.com/hotel-twin/store/tables"
	"github.com/everything-dies/mechanization-takes-command/factory"
	"github.com/everything-dies/mechanization-takes-command/platform"
)

type Input struct {
	PlanID string `json:"-" path:"p"`
}

type BlockItem struct {
	ID           string `json:"id"`
	PlanID       string `json:"planId"`
	Status       string `json:"status"`
	ResultBucket string `json:"resultBucket,omitempty"`
	ResultObject string `json:"resultObject,omitempty"`
}

type Output struct {
	Blocks    []BlockItem `json:"blocks"`
	Truncated bool        `json:"truncated"`
}

func Validate(input Input) error {
	if strings.TrimSpace(input.PlanID) == "" {
		return platform.FieldError{Field: "p", Message: "is required"}
	}
	return nil
}

func Authorize(platform.Identity, Input) error { return nil }

func Steps(ctx context.Context, env factory.Env, input Input) (Output, error) {
	if _, err := tables.Plans.Get(ctx, env.Tx, input.PlanID); err != nil {
		return Output{}, err
	}
	c := tables.GroupBookingBlocks.C
	blocks, err := tables.GroupBookingBlocks.Find(ctx, env.Tx, c.PlanID.Is(input.PlanID), c.ID.Up())
	if err != nil {
		return Output{}, err
	}
	truncated := len(blocks) > 200
	if truncated {
		blocks = blocks[:200]
	}
	items := make([]BlockItem, len(blocks))
	for i, b := range blocks {
		items[i] = BlockItem{
			ID:           b.ID,
			PlanID:       b.PlanID,
			Status:       b.Status,
			ResultBucket: b.ResultBucket,
			ResultObject: b.ResultObject,
		}
	}
	return Output{Blocks: items, Truncated: truncated}, nil
}
