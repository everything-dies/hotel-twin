// Package showresortlevyv2 implements show resort levy v2 with revisions.
package showresortlevyv2

import (
	"context"
	"time"

	"example.com/hotel-twin/store/tables"
	"github.com/everything-dies/mechanization-takes-command/factory"
	"github.com/everything-dies/mechanization-takes-command/platform"
	"github.com/everything-dies/mechanization-takes-command/store"
)

type Input struct{}
type Resource = tables.ResortLevy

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

func Validate(_ Input) error                                   { return nil }
func Authorize(_ platform.Identity, _ Resource, _ Input) error { return nil }

func Steps(ctx context.Context, env factory.Env, row Resource, _ Input) (Output, error) {
	revisions := make([]Revision, 0)
	err := tables.ResortLevyRevisions.Each(ctx, env.Tx, store.All(tables.ResortLevyRevisions.C.LevyID.Is(row.ID)), func(r tables.ResortLevyRevision) bool {
		rev := Revision{
			Revision: r.Revision,
			RateBps:  r.RateBps,
		}
		if r.EffectiveOn.Valid {
			rev.EffectiveOn = r.EffectiveOn.Time.Format(time.DateOnly)
		}
		revisions = append(revisions, rev)
		return true
	}, tables.ResortLevyRevisions.C.Revision.Up())
	if err != nil {
		return Output{}, err
	}
	return Output{
		ID:        row.ID,
		Name:      row.Name,
		RateBps:   row.RateBps,
		Active:    row.Active,
		Revisions: revisions,
	}, nil
}
