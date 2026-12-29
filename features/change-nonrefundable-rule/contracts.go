// Package changenonrefundablerule implements change nonrefundable rule.
package changenonrefundablerule

import (
	"context"
	"strings"

	"example.com/hotel-twin/store/tables"
	"github.com/everything-dies/mechanization-takes-command/factory"
	"github.com/everything-dies/mechanization-takes-command/platform"
)

type Waiver struct {
	ChannelCode string `json:"channelCode"`
	Note        string `json:"note"`
}

type Input struct {
	Name        string   `json:"name"`
	DiscountBps int32    `json:"discountBps"`
	Active      *bool    `json:"active,omitempty"`
	Waivers     []Waiver `json:"waivers"`
}

type Resource = tables.NonrefundableRule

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
		if strings.TrimSpace(w.ChannelCode) == "" {
			return platform.FieldError{Field: "waivers.channelCode", Message: "is required"}
		}
	}
	return nil
}

func Validate(input Input) error                               { return input.Validate() }
func Authorize(_ platform.Identity, _ Resource, _ Input) error { return nil }

func Apply(ctx context.Context, env factory.Env, row Resource, input Input) (Resource, Output, error) {
	row.Name = input.Name
	row.DiscountBps = input.DiscountBps
	if input.Active != nil {
		row.Active = *input.Active
	}
	row.UpdatedAt.Time, row.UpdatedAt.Valid = env.Clock.Now(), true

	if err := tables.NonrefundableWaivers.DeleteWhere(ctx, env.Tx, tables.NonrefundableWaivers.C.RuleID.Is(row.ID)); err != nil {
		return row, Output{}, err
	}
	waivers := make([]Waiver, 0, len(input.Waivers))
	for _, w := range input.Waivers {
		waiver := tables.NonrefundableWaiver{
			ID:          env.NewID(),
			RuleID:      row.ID,
			ChannelCode: w.ChannelCode,
			Note:        w.Note,
		}
		if _, err := tables.NonrefundableWaivers.Put(ctx, env.Tx, waiver, platform.Absent); err != nil {
			return row, Output{}, err
		}
		waivers = append(waivers, w)
	}
	return row, Output{
		ID:          row.ID,
		Name:        row.Name,
		DiscountBps: row.DiscountBps,
		Active:      row.Active,
		Waivers:     waivers,
	}, nil
}
