// Package listupgradeprices lists upgrade prices with items.
package listupgradeprices

import (
	"context"
	"time"

	"example.com/hotel-twin/store/tables"
	"github.com/everything-dies/mechanization-takes-command/factory"
	"github.com/everything-dies/mechanization-takes-command/platform"
	"github.com/everything-dies/mechanization-takes-command/store"
)

type Input struct{}

type Item struct {
	RoomClassCode string `json:"roomClassCode"`
	StayDate      string `json:"stayDate"`
	AmountCents   int64  `json:"amountCents"`
}

type Price struct {
	ID       string `json:"id"`
	Name     string `json:"name"`
	Currency string `json:"currency"`
	Items    []Item `json:"items"`
}

type Output struct {
	Prices    []Price `json:"prices"`
	Truncated bool    `json:"truncated"`
}

func Validate(Input) error                     { return nil }
func Authorize(platform.Identity, Input) error { return nil }

func Steps(ctx context.Context, env factory.Env, _ Input) (Output, error) {
	c := tables.UpgradePrices.C
	prices, err := tables.UpgradePrices.Find(ctx, env.Tx, store.All[tables.UpgradePrice](), c.Name.Up())
	if err != nil {
		return Output{}, err
	}
	truncated := len(prices) > 200
	if truncated {
		prices = prices[:200]
	}
	out := make([]Price, len(prices))
	ic := tables.UpgradePriceItems.C
	for i, p := range prices {
		itemRows, err := tables.UpgradePriceItems.Find(ctx, env.Tx, ic.UpgradePriceID.Is(p.ID), ic.RoomClassCode.Up(), ic.StayDate.Up())
		if err != nil {
			return Output{}, err
		}
		items := make([]Item, len(itemRows))
		for j, it := range itemRows {
			item := Item{
				RoomClassCode: it.RoomClassCode,
				AmountCents:   it.AmountCents,
			}
			if it.StayDate.Valid {
				item.StayDate = it.StayDate.Time.Format(time.DateOnly)
			}
			items[j] = item
		}
		out[i] = Price{
			ID:       p.ID,
			Name:     p.Name,
			Currency: p.Currency,
			Items:    items,
		}
	}
	return Output{Prices: out, Truncated: truncated}, nil
}
