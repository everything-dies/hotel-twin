// Package policy holds the shared fields and rules for cancellation policies.
package policy

import (
	"context"
	"strings"

	"example.com/hotel-twin/lib/plan"
	"example.com/hotel-twin/store/tables"
	"github.com/everything-dies/mechanization-takes-command/factory"
	"github.com/everything-dies/mechanization-takes-command/platform"
	"github.com/everything-dies/mechanization-takes-command/store"
)

type Terms struct {
	Name        string `json:"name"`
	CutoffHours int32  `json:"cutoffHours"`
	PenaltyBps  int32  `json:"penaltyBps"`
}

func (terms Terms) Validate() error {
	switch {
	case strings.TrimSpace(terms.Name) == "":
		return platform.FieldError{Field: "name", Message: "is required"}
	case terms.CutoffHours < 0:
		return platform.FieldError{Field: "cutoffHours", Message: "must be nonnegative"}
	case terms.PenaltyBps < 0 || terms.PenaltyBps > 10000:
		return platform.FieldError{Field: "penaltyBps", Message: "must be between 0 and 10000"}
	}
	return nil
}

func (terms Terms) Set(env factory.Env, row *tables.CancellationPolicy) {
	row.Name, row.CutoffHours, row.PenaltyBps = terms.Name, terms.CutoffHours, terms.PenaltyBps
	row.UpdatedAt.Time, row.UpdatedAt.Valid = env.Clock.Now(), true
}

type Item struct {
	ID string `json:"id"`
	Terms
}

func Show(row tables.CancellationPolicy) Item {
	return Item{ID: row.ID, Terms: Terms{Name: row.Name, CutoffHours: row.CutoffHours, PenaltyBps: row.PenaltyBps}}
}

func CheckUnused(ctx context.Context, tx platform.Tx, id string) error {
	links := tables.PlanRuleLinks.C
	count, err := tables.PlanRuleLinks.Count(ctx, tx, store.All(links.RuleKind.Is("cancellation-policy"), links.RuleID.Is(id)))
	if err != nil {
		return err
	}
	if count > 0 {
		return factory.Conflict("a plan uses this cancellation policy")
	}
	return nil
}

// CheckRuleUnused verifies that no plan is linked to ruleID of the given ruleKind.
func CheckRuleUnused(ctx context.Context, tx platform.Tx, ruleKind, ruleID, description string) error {
	links := tables.PlanRuleLinks.C
	count, err := tables.PlanRuleLinks.Count(ctx, tx, store.All(links.RuleKind.Is(ruleKind), links.RuleID.Is(ruleID)))
	if err != nil {
		return err
	}
	if count > 0 {
		return factory.Conflict(description)
	}
	return nil
}

// CleanupRuleLinksAndTouchPlans removes all plan_rule_links for the given ruleKind and ruleID,
// refusing with platform.ErrGuarded if any linked plan is currently guarded, and touching affected plans.
func CleanupRuleLinksAndTouchPlans(ctx context.Context, env factory.Env, ruleKind, ruleID string) error {
	links := tables.PlanRuleLinks.C
	rows, err := tables.PlanRuleLinks.Find(ctx, env.Tx, store.All(links.RuleKind.Is(ruleKind), links.RuleID.Is(ruleID)))
	if err != nil {
		return err
	}
	if len(rows) == 0 {
		return nil
	}
	seen := make(map[string]bool)
	for _, r := range rows {
		seen[r.PlanID] = true
	}
	for planID := range seen {
		if err := plan.TouchPlan(ctx, env, planID); err != nil {
			return err
		}
	}
	return tables.PlanRuleLinks.DeleteWhere(ctx, env.Tx, store.All(links.RuleKind.Is(ruleKind), links.RuleID.Is(ruleID)))
}

// CleanupLoyaltyExclusionLinksAndTouchPlans removes all plan and upgrade links for a loyalty exclusion.
func CleanupLoyaltyExclusionLinksAndTouchPlans(ctx context.Context, env factory.Env, exclusionID string) error {
	c := tables.PlanLoyaltyExclusions.C
	rows, err := tables.PlanLoyaltyExclusions.Find(ctx, env.Tx, c.ExclusionID.Is(exclusionID))
	if err != nil {
		return err
	}
	seen := make(map[string]bool)
	for _, r := range rows {
		seen[r.PlanID] = true
	}
	for planID := range seen {
		if err := plan.TouchPlan(ctx, env, planID); err != nil {
			return err
		}
	}
	if err := tables.PlanLoyaltyExclusions.DeleteWhere(ctx, env.Tx, c.ExclusionID.Is(exclusionID)); err != nil {
		return err
	}
	if err := tables.RoomClassUpgradeLoyaltyExclusions.DeleteWhere(ctx, env.Tx, tables.RoomClassUpgradeLoyaltyExclusions.C.ExclusionID.Is(exclusionID)); err != nil {
		return err
	}
	return tables.PlanRuleLinks.DeleteWhere(ctx, env.Tx, tables.PlanRuleLinks.C.RuleID.Is(exclusionID))
}

// CleanupRoomClassExclusionLinksAndTouchPlans removes all plan and upgrade links for a room class exclusion.
func CleanupRoomClassExclusionLinksAndTouchPlans(ctx context.Context, env factory.Env, exclusionID string) error {
	c := tables.PlanRoomClassExclusions.C
	rows, err := tables.PlanRoomClassExclusions.Find(ctx, env.Tx, c.ExclusionID.Is(exclusionID))
	if err != nil {
		return err
	}
	seen := make(map[string]bool)
	for _, r := range rows {
		seen[r.PlanID] = true
	}
	for planID := range seen {
		if err := plan.TouchPlan(ctx, env, planID); err != nil {
			return err
		}
	}
	if err := tables.PlanRoomClassExclusions.DeleteWhere(ctx, env.Tx, c.ExclusionID.Is(exclusionID)); err != nil {
		return err
	}
	if err := tables.RoomClassUpgradeRoomExclusions.DeleteWhere(ctx, env.Tx, tables.RoomClassUpgradeRoomExclusions.C.ExclusionID.Is(exclusionID)); err != nil {
		return err
	}
	return tables.PlanRuleLinks.DeleteWhere(ctx, env.Tx, tables.PlanRuleLinks.C.RuleID.Is(exclusionID))
}
