// Package creatememberdiscountrule implements create member discount rule.
package creatememberdiscountrule

import (
	"context"
	"strings"

	"example.com/hotel-twin/store/tables"
	"github.com/everything-dies/mechanization-takes-command/factory"
	"github.com/everything-dies/mechanization-takes-command/platform"
)

type Waiver struct {
	TierCode  string `json:"tierCode"`
	WaiverBps int32  `json:"waiverBps"`
}

type Input struct {
	Name        string   `json:"name"`
	DiscountBps int32    `json:"discountBps"`
	Active      *bool    `json:"active,omitempty"`
	Waivers     []Waiver `json:"waivers"`
}

type Output struct {
	ID          string   `json:"id"`
	Name        string   `json:"name"`
	DiscountBps int32    `json:"discountBps"`
	Active      bool     `json:"active"`
	Waivers     []Waiver `json:"waivers"`
}

func (input Input) Validate() error {
	if strings.TrimSpace(input.Name) == "" {
		return platform.FieldError{Field: "name", Message: "is required"}
	}
	if input.DiscountBps < 0 || input.DiscountBps > 10000 {
		return platform.FieldError{Field: "discountBps", Message: "must be between 0 and 10000"}
	}
	for _, w := range input.Waivers {
		if strings.TrimSpace(w.TierCode) == "" {
			return platform.FieldError{Field: "waivers.tierCode", Message: "is required"}
		}
		if w.WaiverBps < 0 || w.WaiverBps > 10000 {
			return platform.FieldError{Field: "waivers.waiverBps", Message: "must be between 0 and 10000"}
		}
	}
	return nil
}

func Validate(input Input) error                   { return input.Validate() }
func Authorize(_ platform.Identity, _ Input) error { return nil }

func Steps(ctx context.Context, env factory.Env, input Input) (Output, error) {
	id := env.NewID()
	active := true
	if input.Active != nil {
		active = *input.Active
	}
	row := tables.MemberDiscountRule{
		ID:          id,
		Name:        input.Name,
		DiscountBps: input.DiscountBps,
		Active:      active,
	}
	row.UpdatedAt.Time, row.UpdatedAt.Valid = env.Clock.Now(), true
	stored, err := tables.MemberDiscountRules.Put(ctx, env.Tx, row, platform.Absent)
	if err != nil {
		return Output{}, err
	}
	waivers := make([]Waiver, 0, len(input.Waivers))
	for _, w := range input.Waivers {
		waiver := tables.MemberDiscountWaiver{
			ID:        env.NewID(),
			RuleID:    stored.ID,
			TierCode:  w.TierCode,
			WaiverBps: w.WaiverBps,
		}
		if _, err := tables.MemberDiscountWaivers.Put(ctx, env.Tx, waiver, platform.Absent); err != nil {
			return Output{}, err
		}
		waivers = append(waivers, w)
	}
	return Output{
		ID:          stored.ID,
		Name:        stored.Name,
		DiscountBps: stored.DiscountBps,
		Active:      stored.Active,
		Waivers:     waivers,
	}, nil
}

func Audit(_ Input, output Output) factory.Change {
	return factory.Change{Subject: "member_discount_rules/" + output.ID}
}
