// Package listearlybookingrulesv2 lists early booking rules v2 with waivers.
package listearlybookingrulesv2

import (
	"context"

	"example.com/hotel-twin/store/tables"
	"github.com/everything-dies/mechanization-takes-command/factory"
	"github.com/everything-dies/mechanization-takes-command/platform"
	"github.com/everything-dies/mechanization-takes-command/store"
)

type Input struct{}

type Waiver struct {
	RoomClassCode string `json:"roomClassCode"`
	WaiverBps     int32  `json:"waiverBps"`
}

type Rule struct {
	ID          string   `json:"id"`
	Name        string   `json:"name"`
	LeadDays    int32    `json:"leadDays"`
	DiscountBps int32    `json:"discountBps"`
	Active      bool     `json:"active"`
	Waivers     []Waiver `json:"waivers"`
}

type Output struct {
	Rules     []Rule `json:"rules"`
	Truncated bool   `json:"truncated"`
}

func Validate(Input) error                     { return nil }
func Authorize(platform.Identity, Input) error { return nil }

func Steps(ctx context.Context, env factory.Env, _ Input) (Output, error) {
	c := tables.EarlyBookingRules.C
	rules, err := tables.EarlyBookingRules.Find(ctx, env.Tx, store.All[tables.EarlyBookingRule](), c.Name.Up())
	if err != nil {
		return Output{}, err
	}
	truncated := len(rules) > 200
	if truncated {
		rules = rules[:200]
	}
	out := make([]Rule, len(rules))
	wc := tables.EarlyBookingWaivers.C
	for i, r := range rules {
		waivers, err := tables.EarlyBookingWaivers.Find(ctx, env.Tx, wc.RuleID.Is(r.ID), wc.RoomClassCode.Up())
		if err != nil {
			return Output{}, err
		}
		waiverItems := make([]Waiver, len(waivers))
		for j, w := range waivers {
			waiverItems[j] = Waiver{
				RoomClassCode: w.RoomClassCode,
				WaiverBps:     w.WaiverBps,
			}
		}
		out[i] = Rule{
			ID:          r.ID,
			Name:        r.Name,
			LeadDays:    r.LeadDays,
			DiscountBps: r.DiscountBps,
			Active:      r.Active,
			Waivers:     waiverItems,
		}
	}
	return Output{Rules: out, Truncated: truncated}, nil
}
