// Package guestsegmentsimports implements guest segment imports search.
package guestsegmentsimports

import (
	"context"

	"example.com/hotel-twin/store/tables"
	"github.com/everything-dies/mechanization-takes-command/factory"
	"github.com/everything-dies/mechanization-takes-command/platform"
	"github.com/everything-dies/mechanization-takes-command/store"
)

type Input struct {
	Limit  int    `json:"limit"`
	Cursor string `json:"cursor"`
	After  string `json:"after"`
}

type SegmentItem struct {
	ID            string `json:"id"`
	Name          string `json:"name"`
	Active        bool   `json:"active"`
	CriteriaCount int    `json:"criteriaCount"`
}

type Output struct {
	Items      []SegmentItem `json:"items"`
	NextCursor string        `json:"nextCursor,omitempty"`
}

func Validate(_ Input) error                       { return nil }
func Authorize(_ platform.Identity, _ Input) error { return nil }

func Steps(ctx context.Context, env factory.Env, input Input) (Output, error) {
	limit := input.Limit
	if limit <= 0 || limit > 100 {
		limit = 50
	}
	after := input.Cursor
	if after == "" {
		after = input.After
	}
	c := tables.GuestSegments.C
	var preds []store.Filter[tables.GuestSegment]
	if after != "" {
		preds = append(preds, c.ID.Above(after))
	}
	pred := store.All(preds...)
	var rows []tables.GuestSegment
	err := tables.GuestSegments.Each(ctx, env.Tx, pred, func(row tables.GuestSegment) bool {
		rows = append(rows, row)
		return len(rows) <= limit
	}, c.ID.Up())
	if err != nil {
		return Output{}, err
	}
	var nextCursor string
	if len(rows) > limit {
		nextCursor = rows[limit-1].ID
		rows = rows[:limit]
	}
	items := make([]SegmentItem, len(rows))
	for i, r := range rows {
		count, _ := tables.GuestSegmentCriteria.Count(ctx, env.Tx, tables.GuestSegmentCriteria.C.SegmentID.Is(r.ID))
		items[i] = SegmentItem{
			ID:            r.ID,
			Name:          r.Name,
			Active:        r.Active,
			CriteriaCount: int(count),
		}
	}
	return Output{Items: items, NextCursor: nextCursor}, nil
}
