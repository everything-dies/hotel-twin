// Package changeresortlevy implements change resort levy.
package changeresortlevy

import (
	"context"
	"strings"
	"time"

	"example.com/hotel-twin/store/tables"
	"github.com/everything-dies/mechanization-takes-command/factory"
	"github.com/everything-dies/mechanization-takes-command/platform"
	"github.com/everything-dies/mechanization-takes-command/store"
)

type Input struct {
	Name        string `json:"name"`
	RateBps     int32  `json:"rateBps"`
	Active      *bool  `json:"active,omitempty"`
	EffectiveOn string `json:"effectiveOn,omitempty"`
}

type Revision struct {
	Revision    int32  `json:"revision"`
	RateBps     int32  `json:"rateBps"`
	EffectiveOn string `json:"effectiveOn"`
}

type Resource = tables.ResortLevy

type Output struct {
	ID        string     `json:"id"`
	Name      string     `json:"name"`
	RateBps   int32      `json:"rateBps"`
	Active    bool       `json:"active"`
	Revisions []Revision `json:"revisions"`
}

func (input Input) Validate() error {
	if strings.TrimSpace(input.Name) == "" {
		return platform.FieldError{Field: "name", Message: "is required"}
	}
	if input.RateBps < 0 || input.RateBps > 10000 {
		return platform.FieldError{Field: "rateBps", Message: "must be between 0 and 10000"}
	}
	if input.EffectiveOn != "" {
		if _, err := time.Parse(time.DateOnly, input.EffectiveOn); err != nil {
			return platform.FieldError{Field: "effectiveOn", Message: "must be YYYY-MM-DD"}
		}
	}
	return nil
}

func Validate(input Input) error                               { return input.Validate() }
func Authorize(_ platform.Identity, _ Resource, _ Input) error { return nil }

func Apply(ctx context.Context, env factory.Env, row Resource, input Input) (Resource, Output, error) {
	var maxRev int32
	err := tables.ResortLevyRevisions.Each(ctx, env.Tx, store.All(tables.ResortLevyRevisions.C.LevyID.Is(row.ID)), func(r tables.ResortLevyRevision) bool {
		if r.Revision > maxRev {
			maxRev = r.Revision
		}
		return true
	})
	if err != nil {
		return row, Output{}, err
	}

	newRev := maxRev + 1
	revID := env.NewID()
	now := env.Clock.Now()

	effectiveDate := now
	if input.EffectiveOn != "" {
		if t, parseErr := time.Parse(time.DateOnly, input.EffectiveOn); parseErr == nil {
			effectiveDate = t
		}
	}

	rev := tables.ResortLevyRevision{
		ID:       revID,
		LevyID:   row.ID,
		Revision: newRev,
		RateBps:  input.RateBps,
	}
	rev.EffectiveOn.Time, rev.EffectiveOn.Valid = effectiveDate, true
	if _, putErr := tables.ResortLevyRevisions.Put(ctx, env.Tx, rev, platform.Absent); putErr != nil {
		return row, Output{}, putErr
	}

	row.Name = input.Name
	row.RateBps = input.RateBps
	if input.Active != nil {
		row.Active = *input.Active
	}
	row.UpdatedAt.Time, row.UpdatedAt.Valid = now, true

	revisions := make([]Revision, 0)
	err = tables.ResortLevyRevisions.Each(ctx, env.Tx, store.All(tables.ResortLevyRevisions.C.LevyID.Is(row.ID)), func(r tables.ResortLevyRevision) bool {
		effectiveStr := ""
		if r.EffectiveOn.Valid {
			effectiveStr = r.EffectiveOn.Time.Format(time.DateOnly)
		}
		revisions = append(revisions, Revision{
			Revision:    r.Revision,
			RateBps:     r.RateBps,
			EffectiveOn: effectiveStr,
		})
		return true
	}, tables.ResortLevyRevisions.C.Revision.Up())
	if err != nil {
		return row, Output{}, err
	}

	return row, Output{
		ID:        row.ID,
		Name:      row.Name,
		RateBps:   row.RateBps,
		Active:    row.Active,
		Revisions: revisions,
	}, nil
}
