// Package createguestsegment implements create guest segment.
package createguestsegment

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

func Validate(input Input) error                   { return input.Validate() }
func Authorize(_ platform.Identity, _ Input) error { return nil }

func Steps(ctx context.Context, env factory.Env, input Input) (Output, error) {
	id := env.NewID()
	active := true
	if input.Active != nil {
		active = *input.Active
	}
	row := tables.GuestSegment{
		ID:     id,
		Name:   input.Name,
		Active: active,
	}
	row.UpdatedAt.Time, row.UpdatedAt.Valid = env.Clock.Now(), true
	stored, err := tables.GuestSegments.Put(ctx, env.Tx, row, platform.Absent)
	if err != nil {
		return Output{}, err
	}
	criteria := make([]Criterion, 0, len(input.Criteria))
	for _, c := range input.Criteria {
		crit := tables.GuestSegmentCriterium{
			ID:             env.NewID(),
			SegmentID:      stored.ID,
			CriterionKey:   c.Key,
			CriterionValue: c.Value,
		}
		if _, err := tables.GuestSegmentCriteria.Put(ctx, env.Tx, crit, platform.Absent); err != nil {
			return Output{}, err
		}
		criteria = append(criteria, c)
	}
	return Output{
		ID:       stored.ID,
		Name:     stored.Name,
		Active:   stored.Active,
		Criteria: criteria,
	}, nil
}

func Audit(_ Input, output Output) factory.Change {
	return factory.Change{Subject: "guest_segments/" + output.ID}
}
