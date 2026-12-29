// Package changeguestsegment implements change guest segment.
package changeguestsegment

import (
	"context"
	"strings"

	"example.com/hotel-twin/store/tables"
	"github.com/everything-dies/mechanization-takes-command/factory"
	"github.com/everything-dies/mechanization-takes-command/platform"
)

type Criterion struct {
	Key   string `json:"key"`
	Value string `json:"value"`
}

type Input struct {
	Name     string      `json:"name"`
	Active   *bool       `json:"active,omitempty"`
	Criteria []Criterion `json:"criteria"`
}

type Resource = tables.GuestSegment

type Output struct {
	ID       string      `json:"id"`
	Name     string      `json:"name"`
	Active   bool        `json:"active"`
	Criteria []Criterion `json:"criteria"`
}

func (input Input) Validate() error {
	if strings.TrimSpace(input.Name) == "" {
		return platform.FieldError{Field: "name", Message: "is required"}
	}
	for _, c := range input.Criteria {
		if strings.TrimSpace(c.Key) == "" {
			return platform.FieldError{Field: "criteria.key", Message: "is required"}
		}
		if strings.TrimSpace(c.Value) == "" {
			return platform.FieldError{Field: "criteria.value", Message: "is required"}
		}
	}
	return nil
}

func Validate(input Input) error                               { return input.Validate() }
func Authorize(_ platform.Identity, _ Resource, _ Input) error { return nil }

func Apply(ctx context.Context, env factory.Env, row Resource, input Input) (Resource, Output, error) {
	row.Name = input.Name
	if input.Active != nil {
		row.Active = *input.Active
	}
	row.UpdatedAt.Time, row.UpdatedAt.Valid = env.Clock.Now(), true

	if err := tables.GuestSegmentCriteria.DeleteWhere(ctx, env.Tx, tables.GuestSegmentCriteria.C.SegmentID.Is(row.ID)); err != nil {
		return row, Output{}, err
	}
	criteria := make([]Criterion, 0, len(input.Criteria))
	for _, c := range input.Criteria {
		crit := tables.GuestSegmentCriterium{
			ID:             env.NewID(),
			SegmentID:      row.ID,
			CriterionKey:   c.Key,
			CriterionValue: c.Value,
		}
		if _, err := tables.GuestSegmentCriteria.Put(ctx, env.Tx, crit, platform.Absent); err != nil {
			return row, Output{}, err
		}
		criteria = append(criteria, c)
	}
	return row, Output{
		ID:       row.ID,
		Name:     row.Name,
		Active:   row.Active,
		Criteria: criteria,
	}, nil
}
