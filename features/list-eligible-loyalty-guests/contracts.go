// Package listeligibleloyaltyguests implements list eligible loyalty guests.
package listeligibleloyaltyguests

import (
	"example.com/hotel-twin/store/tables"
	"github.com/everything-dies/mechanization-takes-command/platform"
	"github.com/everything-dies/mechanization-takes-command/store"
)

type Input struct{}
type Row = tables.EligibleLoyaltyGuest
type Output struct {
	ID        string `json:"id"`
	GuestCode string `json:"guestCode"`
	TierCode  string `json:"tierCode"`
	Active    bool   `json:"active"`
}

func Validate(_ Input) error                       { return nil }
func Authorize(_ platform.Identity, _ Input) error { return nil }

func Filter(_ platform.Identity, _ Input) store.Filter[Row] {
	return store.All[Row]()
}

func Show(row Row) Output {
	return Output{
		ID:        row.ID,
		GuestCode: row.GuestCode,
		TierCode:  row.TierCode,
		Active:    row.Active,
	}
}
