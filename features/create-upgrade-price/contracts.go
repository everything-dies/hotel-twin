// Package createupgradeprice creates a price and its daily room class amounts.
package createupgradeprice

import (
	"context"
	"strings"
	"time"

	"example.com/hotel-twin/store/tables"
	"github.com/everything-dies/mechanization-takes-command/factory"
	"github.com/everything-dies/mechanization-takes-command/platform"
)

type Input struct {
	Name     string `json:"name"`
	Currency string `json:"currency"`
	Items    []Item `json:"items"`
}

type Item struct {
	RoomClassCode string `json:"roomClassCode"`
	StayDate      string `json:"stayDate"`
	AmountCents   int64  `json:"amountCents"`
}

type Output struct {
	ID      string `json:"id"`
	Version int64  `json:"version"`
	Count   int    `json:"count"`
}

func Validate(input Input) error {
	if strings.TrimSpace(input.Name) == "" {
		return platform.FieldError{Field: "name", Message: "is required"}
	}
	if strings.TrimSpace(input.Currency) == "" {
		return platform.FieldError{Field: "currency", Message: "is required"}
	}
	if len(input.Items) > 100000 {
		return platform.FieldError{Field: "items", Message: "must contain at most 100000 rows"}
	}
	return nil
}

func Authorize(platform.Identity, Input) error { return nil }

func Steps(ctx context.Context, env factory.Env, input Input) (Output, error) {
	price := tables.UpgradePrice{ID: env.NewID(), Name: input.Name, Currency: input.Currency}
	price.UpdatedAt.Time, price.UpdatedAt.Valid = env.Clock.Now(), true
	rows := make([]tables.UpgradePriceItem, len(input.Items))
	for i, item := range input.Items {
		date, err := time.Parse(time.DateOnly, item.StayDate)
		if err != nil || date.Year() == 0 || strings.TrimSpace(item.RoomClassCode) == "" || item.AmountCents < 0 {
			return Output{}, platform.FieldError{Field: "items", Message: "each row needs a room class, valid stay date and nonnegative amount"}
		}
		row := &rows[i]
		row.ID, row.UpgradePriceID = env.NewID(), price.ID
		row.RoomClassCode, row.AmountCents = item.RoomClassCode, item.AmountCents
		row.StayDate.Time, row.StayDate.Valid = date, true
	}
	stored, err := tables.UpgradePrices.Put(ctx, env.Tx, price, platform.Absent)
	if err != nil {
		return Output{}, err
	}
	items := tables.UpgradePriceItems
	err = items.Replace(ctx, env.Tx, items.C.UpgradePriceID.Is(stored.ID), rows)
	return Output{ID: stored.ID, Version: stored.Version, Count: len(rows)}, err
}

func Audit(_ Input, output Output) factory.Change {
	return factory.Change{Subject: "upgrade_prices/" + output.ID, Detail: map[string]any{"count": output.Count}}
}
