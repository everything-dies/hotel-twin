// Package showmemberdiscountrule implements show member discount rule with waivers.
package showmemberdiscountrule

import (
	"context"

	"example.com/hotel-twin/store/tables"
	"github.com/everything-dies/mechanization-takes-command/factory"
	"github.com/everything-dies/mechanization-takes-command/platform"
	"github.com/everything-dies/mechanization-takes-command/store"
)

type Input struct{}
type Resource = tables.MemberDiscountRule

type Waiver struct {
	TierCode  string `json:"tierCode"`
	WaiverBps int32  `json:"waiverBps"`
}

type Output struct {
	ID          string   `json:"id"`
	Name        string   `json:"name"`
	DiscountBps int32    `json:"discountBps"`
	Active      bool     `json:"active"`
	Waivers     []Waiver `json:"waivers"`
}

func Validate(_ Input) error                                   { return nil }
func Authorize(_ platform.Identity, _ Resource, _ Input) error { return nil }

func Steps(ctx context.Context, env factory.Env, row Resource, _ Input) (Output, error) {
	waivers := make([]Waiver, 0)
	err := tables.MemberDiscountWaivers.Each(ctx, env.Tx, store.All(tables.MemberDiscountWaivers.C.RuleID.Is(row.ID)), func(w tables.MemberDiscountWaiver) bool {
		waivers = append(waivers, Waiver{
			TierCode:  w.TierCode,
			WaiverBps: w.WaiverBps,
		})
		return true
	}, tables.MemberDiscountWaivers.C.TierCode.Up())
	if err != nil {
		return Output{}, err
	}
	return Output{
		ID:          row.ID,
		Name:        row.Name,
		DiscountBps: row.DiscountBps,
		Active:      row.Active,
		Waivers:     waivers,
	}, nil
}
