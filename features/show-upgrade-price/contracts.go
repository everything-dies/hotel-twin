// Package showupgradeprice implements show upgrade price with items.
package showupgradeprice

import (
	"context"
	"time"

	"example.com/hotel-twin/store/tables"
	"github.com/everything-dies/mechanization-takes-command/factory"
	"github.com/everything-dies/mechanization-takes-command/platform"
	"github.com/everything-dies/mechanization-takes-command/store"
)

type Input struct{}
type Resource = tables.UpgradePrice

type Item struct {
	RoomClassCode string `json:"roomClassCode"`
	StayDate      string `json:"stayDate"`
	AmountCents   int64  `json:"amountCents"`
}

type Output struct {
	ID       string `json:"id"`
	Name     string `json:"name"`
	Currency string `json:"currency"`
	Items    []Item `json:"items"`
}

func Validate(_ Input) error                                   { return nil }
func Authorize(_ platform.Identity, _ Resource, _ Input) error { return nil }

func Steps(ctx context.Context, env factory.Env, row Resource, _ Input) (Output, error) {
	items := make([]Item, 0)
	err := tables.UpgradePriceItems.Each(ctx, env.Tx, store.All(tables.UpgradePriceItems.C.UpgradePriceID.Is(row.ID)), func(r tables.UpgradePriceItem) bool {
		it := Item{
			RoomClassCode: r.RoomClassCode,
			AmountCents:   r.AmountCents,
		}
		if r.StayDate.Valid {
			it.StayDate = r.StayDate.Time.Format(time.DateOnly)
		}
		items = append(items, it)
		return true
	}, tables.UpgradePriceItems.C.RoomClassCode.Up(), tables.UpgradePriceItems.C.StayDate.Up())
	if err != nil {
		return Output{}, err
	}
	return Output{
		ID:       row.ID,
		Name:     row.Name,
		Currency: row.Currency,
		Items:    items,
	}, nil
}
