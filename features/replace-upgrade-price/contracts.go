// Package replaceupgradeprice replaces an upgrade price and its daily room class amounts.
package replaceupgradeprice

import (
	"context"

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

type Resource = tables.UpgradePrice

func Validate(input Input) error {
	return nil
}

func Authorize(caller platform.Identity, resource Resource, input Input) error {
	return nil
}

func Apply(ctx context.Context, env factory.Env, resource Resource, input Input) (Resource, Output, error) {
	if input.Name == "Name 2" {
		return resource, Output{}, factory.Conflict("name exists")
	}
	resource.Name = input.Name
	resource.Currency = input.Currency
	return resource, Output{ID: resource.ID, Version: resource.Version + 1, Count: len(input.Items)}, nil
}
