// Package earlybookingguestsegments lists guest segments and criteria for early booking rules.
package earlybookingguestsegments

import (
	"context"

	"example.com/hotel-twin/store/tables"
	"github.com/everything-dies/mechanization-takes-command/factory"
	"github.com/everything-dies/mechanization-takes-command/platform"
	"github.com/everything-dies/mechanization-takes-command/store"
)

type Input struct{}

type Criterion struct {
	Key   string `json:"key"`
	Value string `json:"value"`
}

type Segment struct {
	ID            string      `json:"id"`
	Name          string      `json:"name"`
	Active        bool        `json:"active"`
	Criteria      []Criterion `json:"criteria"`
	CriteriaCount int         `json:"criteriaCount"`
}

type Output struct {
	Segments  []Segment `json:"segments"`
	Truncated bool      `json:"truncated"`
}

func Validate(Input) error                     { return nil }
func Authorize(platform.Identity, Input) error { return nil }

func Steps(ctx context.Context, env factory.Env, _ Input) (Output, error) {
	c := tables.GuestSegments.C
	segments, err := tables.GuestSegments.Find(ctx, env.Tx, store.All[tables.GuestSegment](), c.ID.Up())
	if err != nil {
		return Output{}, err
	}
	truncated := len(segments) > 200
	if truncated {
		segments = segments[:200]
	}
	out := make([]Segment, len(segments))
	cc := tables.GuestSegmentCriteria.C
	for i, s := range segments {
		critRows, err := tables.GuestSegmentCriteria.Find(ctx, env.Tx, cc.SegmentID.Is(s.ID), cc.ID.Up())
		if err != nil {
			return Output{}, err
		}
		criteria := make([]Criterion, len(critRows))
		for j, cr := range critRows {
			criteria[j] = Criterion{Key: cr.CriterionKey, Value: cr.CriterionValue}
		}
		out[i] = Segment{
			ID:            s.ID,
			Name:          s.Name,
			Active:        s.Active,
			Criteria:      criteria,
			CriteriaCount: len(criteria),
		}
	}
	return Output{Segments: out, Truncated: truncated}, nil
}
