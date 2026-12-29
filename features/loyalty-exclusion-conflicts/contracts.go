// Package loyaltyexclusionconflicts lists usage conflicts for a loyalty exclusion.
package loyaltyexclusionconflicts

import (
	"context"
	"strings"

	"example.com/hotel-twin/store/tables"
	"github.com/everything-dies/mechanization-takes-command/factory"
	"github.com/everything-dies/mechanization-takes-command/platform"
)

type Input struct {
	ID string `json:"-" path:"id"`
}

type Conflict struct {
	Kind        string `json:"kind"`
	ID          string `json:"id"`
	ReferenceID string `json:"referenceId"`
}

type Output struct {
	Conflicts []Conflict `json:"conflicts"`
	Truncated bool       `json:"truncated"`
}

func Validate(input Input) error {
	if strings.TrimSpace(input.ID) == "" {
		return platform.FieldError{Field: "id", Message: "is required"}
	}
	return nil
}

func Authorize(platform.Identity, Input) error { return nil }

func Steps(ctx context.Context, env factory.Env, input Input) (Output, error) {
	if _, err := tables.LoyaltyExclusions.Get(ctx, env.Tx, input.ID); err != nil {
		return Output{}, err
	}
	var conflicts []Conflict
	ple := tables.PlanLoyaltyExclusions.C
	planExcl, err := tables.PlanLoyaltyExclusions.Find(ctx, env.Tx, ple.ExclusionID.Is(input.ID))
	if err != nil {
		return Output{}, err
	}
	for _, p := range planExcl {
		conflicts = append(conflicts, Conflict{Kind: "plan", ID: p.ID, ReferenceID: p.PlanID})
	}
	ule := tables.RoomClassUpgradeLoyaltyExclusions.C
	upgExcl, err := tables.RoomClassUpgradeLoyaltyExclusions.Find(ctx, env.Tx, ule.ExclusionID.Is(input.ID))
	if err != nil {
		return Output{}, err
	}
	for _, u := range upgExcl {
		conflicts = append(conflicts, Conflict{Kind: "room_class_upgrade", ID: u.ID, ReferenceID: u.UpgradeID})
	}
	truncated := len(conflicts) > 200
	if truncated {
		conflicts = conflicts[:200]
	}
	if conflicts == nil {
		conflicts = []Conflict{}
	}
	return Output{Conflicts: conflicts, Truncated: truncated}, nil
}
