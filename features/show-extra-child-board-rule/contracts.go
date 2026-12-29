// Package showextrachildboardrule implements show extra child board rule with waivers.
package showextrachildboardrule

import (
	"context"

	"example.com/hotel-twin/store/tables"
	"github.com/everything-dies/mechanization-takes-command/factory"
	"github.com/everything-dies/mechanization-takes-command/platform"
	"github.com/everything-dies/mechanization-takes-command/store"
)

type Input struct{}
type Resource = tables.ExtraChildBoardRule

type Waiver struct {
	ChildAgeID string `json:"childAgeId"`
	Waived     bool   `json:"waived"`
}

type Output struct {
	ID       string   `json:"id"`
	Name     string   `json:"name"`
	FeeCents int64    `json:"feeCents"`
	Active   bool     `json:"active"`
	Waivers  []Waiver `json:"waivers"`
}

func Validate(_ Input) error                                   { return nil }
func Authorize(_ platform.Identity, _ Resource, _ Input) error { return nil }

func Steps(ctx context.Context, env factory.Env, row Resource, _ Input) (Output, error) {
	waivers := make([]Waiver, 0)
	err := tables.ExtraChildBoardWaivers.Each(ctx, env.Tx, store.All(tables.ExtraChildBoardWaivers.C.RuleID.Is(row.ID)), func(w tables.ExtraChildBoardWaiver) bool {
		waivers = append(waivers, Waiver{
			ChildAgeID: w.ChildAgeID,
			Waived:     w.Waived,
		})
		return true
	}, tables.ExtraChildBoardWaivers.C.ChildAgeID.Up())
	if err != nil {
		return Output{}, err
	}
	return Output{
		ID:       row.ID,
		Name:     row.Name,
		FeeCents: row.FeeCents,
		Active:   row.Active,
		Waivers:  waivers,
	}, nil
}
