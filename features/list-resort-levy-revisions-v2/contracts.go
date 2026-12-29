// Package listresortlevyrevisionsv2 lists revisions for a resort levy v2.
package listresortlevyrevisionsv2

import (
	"context"
	"strings"
	"time"

	"example.com/hotel-twin/store/tables"
	"github.com/everything-dies/mechanization-takes-command/factory"
	"github.com/everything-dies/mechanization-takes-command/platform"
)

type Input struct {
	ID string `json:"-" path:"id"`
}

type Revision struct {
	Revision    int32  `json:"revision"`
	RateBps     int32  `json:"rateBps"`
	EffectiveOn string `json:"effectiveOn,omitempty"`
}

type Output struct {
	Revisions []Revision `json:"revisions"`
	Truncated bool       `json:"truncated"`
}

func Validate(input Input) error {
	if strings.TrimSpace(input.ID) == "" {
		return platform.FieldError{Field: "id", Message: "is required"}
	}
	return nil
}

func Authorize(platform.Identity, Input) error { return nil }

func Steps(ctx context.Context, env factory.Env, input Input) (Output, error) {
	if _, err := tables.ResortLevies.Get(ctx, env.Tx, input.ID); err != nil {
		return Output{}, err
	}
	c := tables.ResortLevyRevisions.C
	rows, err := tables.ResortLevyRevisions.Find(ctx, env.Tx, c.LevyID.Is(input.ID), c.Revision.Up())
	if err != nil {
		return Output{}, err
	}
	truncated := len(rows) > 200
	if truncated {
		rows = rows[:200]
	}
	revisions := make([]Revision, len(rows))
	for i, r := range rows {
		rev := Revision{
			Revision: r.Revision,
			RateBps:  r.RateBps,
		}
		if r.EffectiveOn.Valid {
			rev.EffectiveOn = r.EffectiveOn.Time.Format(time.DateOnly)
		}
		revisions[i] = rev
	}
	return Output{Revisions: revisions, Truncated: truncated}, nil
}
