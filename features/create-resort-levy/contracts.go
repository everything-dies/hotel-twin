// Package createresortlevy implements create resort levy.
package createresortlevy

import (
	"context"
	"strings"
	"time"

	"example.com/hotel-twin/store/tables"
	"github.com/everything-dies/mechanization-takes-command/factory"
	"github.com/everything-dies/mechanization-takes-command/platform"
)

type Input struct {
	Name        string `json:"name"`
	RateBps     int32  `json:"rateBps"`
	EffectiveOn string `json:"effectiveOn,omitempty"`
}

type Revision struct {
	Revision    int32  `json:"revision"`
	RateBps     int32  `json:"rateBps"`
	EffectiveOn string `json:"effectiveOn"`
}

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

func Validate(input Input) error                   { return input.Validate() }
func Authorize(_ platform.Identity, _ Input) error { return nil }

func Steps(ctx context.Context, env factory.Env, input Input) (Output, error) {
	id := env.NewID()
	revID := env.NewID()
	now := env.Clock.Now()

	levy := tables.ResortLevy{
		ID:      id,
		Name:    input.Name,
		RateBps: input.RateBps,
		Active:  true,
	}
	levy.UpdatedAt.Time, levy.UpdatedAt.Valid = now, true
	stored, err := tables.ResortLevies.Put(ctx, env.Tx, levy, platform.Absent)
	if err != nil {
		return Output{}, err
	}

	effectiveDate := now
	effectiveStr := now.Format(time.DateOnly)
	if input.EffectiveOn != "" {
		if t, err := time.Parse(time.DateOnly, input.EffectiveOn); err == nil {
			effectiveDate = t
			effectiveStr = input.EffectiveOn
		}
	}

	rev := tables.ResortLevyRevision{
		ID:       revID,
		LevyID:   stored.ID,
		Revision: 1,
		RateBps:  stored.RateBps,
	}
	rev.EffectiveOn.Time, rev.EffectiveOn.Valid = effectiveDate, true
	if _, err := tables.ResortLevyRevisions.Put(ctx, env.Tx, rev, platform.Absent); err != nil {
		return Output{}, err
	}

	return Output{
		ID:      stored.ID,
		Name:    stored.Name,
		RateBps: stored.RateBps,
		Active:  stored.Active,
		Revisions: []Revision{
			{
				Revision:    1,
				RateBps:     stored.RateBps,
				EffectiveOn: effectiveStr,
			},
		},
	}, nil
}

func Audit(_ Input, output Output) factory.Change {
	return factory.Change{Subject: "resort_levies/" + output.ID}
}
