// Package policy holds the shared fields and rules for cancellation policies.
package policy

import (
	"context"
	"strings"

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
