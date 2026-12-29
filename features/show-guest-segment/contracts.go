// Package showguestsegment implements show guest segment.
package showguestsegment

import (
	"context"

	"example.com/hotel-twin/store/tables"
	"github.com/everything-dies/mechanization-takes-command/factory"
	"github.com/everything-dies/mechanization-takes-command/platform"
	"github.com/everything-dies/mechanization-takes-command/store"
)

type Input struct{}
type Resource = tables.GuestSegment

type Criterion struct {
	Key   string `json:"key"`
	Value string `json:"value"`
}

type Output struct {
	ID       string      `json:"id"`
	Name     string      `json:"name"`
	Active   bool        `json:"active"`
	Criteria []Criterion `json:"criteria"`
}

func Validate(_ Input) error                                   { return nil }
func Authorize(_ platform.Identity, _ Resource, _ Input) error { return nil }

func Steps(ctx context.Context, env factory.Env, row Resource, _ Input) (Output, error) {
	criteria := make([]Criterion, 0)
	err := tables.GuestSegmentCriteria.Each(ctx, env.Tx, store.All(tables.GuestSegmentCriteria.C.SegmentID.Is(row.ID)), func(c tables.GuestSegmentCriterium) bool {
		criteria = append(criteria, Criterion{
			Key:   c.CriterionKey,
			Value: c.CriterionValue,
		})
		return true
	}, tables.GuestSegmentCriteria.C.CriterionKey.Up())
	if err != nil {
		return Output{}, err
	}
	return Output{
		ID:       row.ID,
		Name:     row.Name,
		Active:   row.Active,
		Criteria: criteria,
	}, nil
}
