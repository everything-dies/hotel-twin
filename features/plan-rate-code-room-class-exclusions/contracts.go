// Package planratecoderoomclassexclusions lists room class exclusions for a plan rate code.
package planratecoderoomclassexclusions

import (
	"context"
	"strings"

	"example.com/hotel-twin/store/tables"
	"github.com/everything-dies/mechanization-takes-command/factory"
	"github.com/everything-dies/mechanization-takes-command/platform"
	"github.com/everything-dies/mechanization-takes-command/store"
)

type Input struct {
	PlanID string `json:"-" path:"p"`
	Code   string `json:"-" path:"code"`
}

type ExclusionItem struct {
	ID          string `json:"id"`
	PlanID      string `json:"planId"`
	RateCodeID  string `json:"rateCodeId"`
	ExclusionID string `json:"exclusionId"`
	Name        string `json:"name,omitempty"`
}

type Output struct {
	Exclusions []ExclusionItem `json:"exclusions"`
	Truncated  bool            `json:"truncated"`
}

func Validate(input Input) error {
	if strings.TrimSpace(input.PlanID) == "" {
		return platform.FieldError{Field: "p", Message: "is required"}
	}
	if strings.TrimSpace(input.Code) == "" {
		return platform.FieldError{Field: "code", Message: "is required"}
	}
	return nil
}

func Authorize(platform.Identity, Input) error { return nil }

func Steps(ctx context.Context, env factory.Env, input Input) (Output, error) {
	if _, err := tables.Plans.Get(ctx, env.Tx, input.PlanID); err != nil {
		return Output{}, err
	}
	c := tables.PlanRoomClassExclusions.C
	rows, err := tables.PlanRoomClassExclusions.Find(ctx, env.Tx, store.All(c.PlanID.Is(input.PlanID), c.RateCodeID.Is(input.Code)), c.ID.Up())
	if err != nil {
		return Output{}, err
	}
	truncated := len(rows) > 200
	if truncated {
		rows = rows[:200]
	}
	exclusions := make([]ExclusionItem, len(rows))
	for i, r := range rows {
		name := ""
		if excl, err := tables.RoomClassExclusions.Get(ctx, env.Tx, r.ExclusionID); err == nil {
			name = excl.Name
		}
		exclusions[i] = ExclusionItem{
			ID:          r.ID,
			PlanID:      r.PlanID,
			RateCodeID:  r.RateCodeID,
			ExclusionID: r.ExclusionID,
			Name:        name,
		}
	}
	return Output{Exclusions: exclusions, Truncated: truncated}, nil
}
