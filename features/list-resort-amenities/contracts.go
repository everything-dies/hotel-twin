// Package listresortamenities implements list resort amenities.
package listresortamenities

import (
	"example.com/hotel-twin/store/tables"
	"github.com/everything-dies/mechanization-takes-command/platform"
	"github.com/everything-dies/mechanization-takes-command/store"
)

type Input struct{}
type Row = tables.ResortAmenity
type Output struct {
	ID       string `json:"id"`
	Code     string `json:"code"`
	Name     string `json:"name"`
	Category string `json:"category"`
}

func Validate(_ Input) error                       { return nil }
func Authorize(_ platform.Identity, _ Input) error { return nil }

func Filter(_ platform.Identity, _ Input) store.Filter[Row] {
	return store.All[Row]()
}

func Show(row Row) Output {
	return Output{
		ID:       row.ID,
		Code:     row.Code,
		Name:     row.Name,
		Category: row.Category,
	}
}
