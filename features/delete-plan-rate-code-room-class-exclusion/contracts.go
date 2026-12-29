// Package deleteplanratecoderoomclassexclusion implements delete plan rate code room class exclusion.
package deleteplanratecoderoomclassexclusion

import (
	"context"
	"strings"

	"example.com/hotel-twin/lib/plan"
	"example.com/hotel-twin/store/tables"
	"github.com/everything-dies/mechanization-takes-command/factory"
	"github.com/everything-dies/mechanization-takes-command/platform"
	"github.com/everything-dies/mechanization-takes-command/store"
)

type Input struct {
	PlanID      string `json:"-" path:"p"`
	Code        string `json:"-" path:"code"`
	ExclusionID string `json:"-" path:"id"`
}

type Output struct {
	ID string `json:"id"`
}

func Validate(input Input) error {
	if strings.TrimSpace(input.PlanID) == "" {
		return platform.FieldError{Field: "p", Message: "is required"}
	}
	if strings.TrimSpace(input.Code) == "" {
		return platform.FieldError{Field: "code", Message: "is required"}
	}
	if strings.TrimSpace(input.ExclusionID) == "" {
		return platform.FieldError{Field: "id", Message: "is required"}
	}
	return nil
}

func Authorize(platform.Identity, Input) error { return nil }

func Steps(ctx context.Context, env factory.Env, input Input) (Output, error) {
	if err := plan.TouchPlan(ctx, env, input.PlanID); err != nil {
		return Output{}, err
	}
	rc := tables.PlanRateCodes.C
	rateCodes, err := tables.PlanRateCodes.Find(ctx, env.Tx, store.All(
		rc.PlanID.Is(input.PlanID),
		store.Either(rc.Code.Is(input.Code), rc.ID.Is(input.Code)),
	))
	if err != nil {
		return Output{}, err
	}
	if len(rateCodes) == 0 {
		return Output{}, platform.ErrNotFound
	}
	rateCode := rateCodes[0]

	c := tables.PlanRoomClassExclusions.C
	links, err := tables.PlanRoomClassExclusions.Find(ctx, env.Tx, store.All(
		c.PlanID.Is(input.PlanID),
		c.RateCodeID.Is(rateCode.ID),
		store.Either(c.ExclusionID.Is(input.ExclusionID), c.ID.Is(input.ExclusionID)),
	))
	if err != nil {
		return Output{}, err
	}
	if len(links) == 0 {
		return Output{}, platform.ErrNotFound
	}
	if err := tables.PlanRoomClassExclusions.Delete(ctx, env.Tx, links[0].ID); err != nil {
		return Output{}, err
	}
	return Output{ID: links[0].ID}, nil
}

func Audit(input Input, output Output) factory.Change {
	return factory.Change{Subject: "plans/" + input.PlanID}
}
