// Package shownonrefundablerule implements show nonrefundable rule with waivers.
package shownonrefundablerule

import (
	"context"

	"example.com/hotel-twin/store/tables"
	"github.com/everything-dies/mechanization-takes-command/factory"
	"github.com/everything-dies/mechanization-takes-command/platform"
	"github.com/everything-dies/mechanization-takes-command/store"
)

type Input struct{}
type Resource = tables.NonrefundableRule

type Waiver struct {
	ChannelCode string `json:"channelCode"`
	Note        string `json:"note"`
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
	err := tables.NonrefundableWaivers.Each(ctx, env.Tx, store.All(tables.NonrefundableWaivers.C.RuleID.Is(row.ID)), func(w tables.NonrefundableWaiver) bool {
		waivers = append(waivers, Waiver{
			ChannelCode: w.ChannelCode,
			Note:        w.Note,
		})
		return true
	}, tables.NonrefundableWaivers.C.ChannelCode.Up())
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
