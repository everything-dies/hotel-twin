// Package listbreakfastboardrules implements list breakfast board rules.
package listbreakfastboardrules

import (
	"example.com/hotel-twin/store/tables"
	"github.com/everything-dies/mechanization-takes-command/platform"
	"github.com/everything-dies/mechanization-takes-command/store"
)

type Input struct{}
type Row = tables.BreakfastBoardRule
type Output struct {
	ID       string `json:"id"`
	Name     string `json:"name"`
	FeeCents int64  `json:"feeCents"`
	Active   bool   `json:"active"`
}

func Validate(_ Input) error                       { return nil }
func Authorize(_ platform.Identity, _ Input) error { return nil }

func Filter(_ platform.Identity, _ Input) store.Filter[Row] {
	return store.All[Row]()
}

func Show(row Row) Output {
	return Output{
		ID:       row.ID,
		Name:     row.Name,
		FeeCents: row.FeeCents,
		Active:   row.Active,
	}
}
