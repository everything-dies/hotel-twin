// Package showearlybookingrule implements show early booking rule with waivers.
package showearlybookingrule

import (
	"context"

	"example.com/hotel-twin/store/tables"
	"github.com/everything-dies/mechanization-takes-command/factory"
	"github.com/everything-dies/mechanization-takes-command/platform"
	"github.com/everything-dies/mechanization-takes-command/store"
)

type Input struct{}
type Resource = tables.EarlyBookingRule

type Waiver struct {
	RoomClassCode string `json:"roomClassCode"`
	WaiverBps     int32  `json:"waiverBps"`
}

type Output struct {
	ID          string   `json:"id"`
	Name        string   `json:"name"`
	LeadDays    int32    `json:"leadDays"`
	DiscountBps int32    `json:"discountBps"`
	Active      bool     `json:"active"`
	Waivers     []Waiver `json:"waivers"`
}

func Validate(_ Input) error                                   { return nil }
func Authorize(_ platform.Identity, _ Resource, _ Input) error { return nil }

func Steps(ctx context.Context, env factory.Env, row Resource, _ Input) (Output, error) {
	waivers := make([]Waiver, 0)
	err := tables.EarlyBookingWaivers.Each(ctx, env.Tx, store.All(tables.EarlyBookingWaivers.C.RuleID.Is(row.ID)), func(w tables.EarlyBookingWaiver) bool {
		waivers = append(waivers, Waiver{
			RoomClassCode: w.RoomClassCode,
			WaiverBps:     w.WaiverBps,
		})
		return true
	}, tables.EarlyBookingWaivers.C.RoomClassCode.Up())
	if err != nil {
		return Output{}, err
	}
	return Output{
		ID:          row.ID,
		Name:        row.Name,
		LeadDays:    row.LeadDays,
		DiscountBps: row.DiscountBps,
		Active:      row.Active,
		Waivers:     waivers,
	}, nil
}
