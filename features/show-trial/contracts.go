// Package showtrial implements show trial with variants.
package showtrial

import (
	"context"

	"example.com/hotel-twin/store/tables"
	"github.com/everything-dies/mechanization-takes-command/factory"
	"github.com/everything-dies/mechanization-takes-command/platform"
	"github.com/everything-dies/mechanization-takes-command/store"
)

type Input struct{}
type Resource = tables.Trial

type Variant struct {
	Code     string `json:"code"`
	Weight   int32  `json:"weight"`
	Priority int32  `json:"priority"`
}

type Output struct {
	ID       string    `json:"id"`
	Name     string    `json:"name"`
	Status   string    `json:"status"`
	Variants []Variant `json:"variants"`
}

func Validate(_ Input) error                                   { return nil }
func Authorize(_ platform.Identity, _ Resource, _ Input) error { return nil }

func Steps(ctx context.Context, env factory.Env, row Resource, _ Input) (Output, error) {
	variants := make([]Variant, 0)
	err := tables.TrialVariants.Each(ctx, env.Tx, store.All(tables.TrialVariants.C.TrialID.Is(row.ID)), func(v tables.TrialVariant) bool {
		variants = append(variants, Variant{
			Code:     v.Code,
			Weight:   v.Weight,
			Priority: v.Priority,
		})
		return true
	}, tables.TrialVariants.C.Priority.Up(), tables.TrialVariants.C.Code.Up())
	if err != nil {
		return Output{}, err
	}
	return Output{
		ID:       row.ID,
		Name:     row.Name,
		Status:   row.Status,
		Variants: variants,
	}, nil
}
