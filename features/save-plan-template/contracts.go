// Package saveplantemplate computes a preview template for a plan from multiple tables.
package saveplantemplate

import (
	"context"
	"strings"

	"example.com/hotel-twin/lib/plan"
	"example.com/hotel-twin/store/tables"
	"github.com/everything-dies/mechanization-takes-command/factory"
	"github.com/everything-dies/mechanization-takes-command/platform"
)

type Input struct {
	PlanID string `json:"-" path:"p"`
}

type TemplatePreview struct {
	PlanID          string          `json:"planId"`
	Name            string          `json:"name"`
	Status          string          `json:"status"`
	RateCodes       []plan.RateCode `json:"rateCodes"`
	RuleLinksCount  int             `json:"ruleLinksCount"`
	ExclusionsCount int             `json:"exclusionsCount"`
}

type Output struct {
	Preview TemplatePreview `json:"preview"`
}

func Validate(input Input) error {
	if strings.TrimSpace(input.PlanID) == "" {
		return platform.FieldError{Field: "p", Message: "is required"}
	}
	return nil
}

func Authorize(platform.Identity, Input) error { return nil }

func Steps(ctx context.Context, env factory.Env, input Input) (Output, error) {
	p, err := tables.Plans.Get(ctx, env.Tx, input.PlanID)
	if err != nil {
		return Output{}, err
	}
	rc := tables.PlanRateCodes.C
	codes, err := tables.PlanRateCodes.Find(ctx, env.Tx, rc.PlanID.Is(p.ID), rc.Code.Up())
	if err != nil {
		return Output{}, err
	}
	rateCodes := make([]plan.RateCode, len(codes))
	for i, code := range codes {
		rateCodes[i] = plan.RateCode{
			Code:      code.Code,
			Currency:  code.Currency,
			BaseCents: code.BaseCents,
		}
	}
	rlCount, _ := tables.PlanRuleLinks.Count(ctx, env.Tx, tables.PlanRuleLinks.C.PlanID.Is(p.ID))
	rceCount, _ := tables.PlanRoomClassExclusions.Count(ctx, env.Tx, tables.PlanRoomClassExclusions.C.PlanID.Is(p.ID))
	leCount, _ := tables.PlanLoyaltyExclusions.Count(ctx, env.Tx, tables.PlanLoyaltyExclusions.C.PlanID.Is(p.ID))

	preview := TemplatePreview{
		PlanID:          p.ID,
		Name:            p.Name,
		Status:          p.Status,
		RateCodes:       rateCodes,
		RuleLinksCount:  int(rlCount),
		ExclusionsCount: int(rceCount + leCount),
	}
	return Output{Preview: preview}, nil
}
