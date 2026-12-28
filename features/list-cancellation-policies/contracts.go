// Package listcancellationpolicies implements list cancellation policies.
package listcancellationpolicies

import (
	"example.com/hotel-twin/lib/policy"
	"example.com/hotel-twin/store/tables"
	"github.com/everything-dies/mechanization-takes-command/platform"
	"github.com/everything-dies/mechanization-takes-command/store"
)

type Input struct{}
type Row = tables.CancellationPolicy
type Output = policy.Item

func Validate(_ Input) error                       { return nil }
func Authorize(_ platform.Identity, _ Input) error { return nil }

func Filter(_ platform.Identity, _ Input) store.Filter[Row] {
	return tables.CancellationPolicies.C.Active.Is(true)
}

func Show(row Row) Output { return policy.Show(row) }
