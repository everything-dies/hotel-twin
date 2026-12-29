// Package createyieldprojection implements create yield projection.
package createyieldprojection

import (
	"context"
	"strings"
	"time"

	"example.com/hotel-twin/store/tables"
	"github.com/everything-dies/mechanization-takes-command/factory"
	"github.com/everything-dies/mechanization-takes-command/platform"
)

type TargetInput struct {
	TargetCents int64 `json:"targetCents"`
}

type TierInput struct {
	TierCode  string        `json:"tierCode"`
	WeightBps int32         `json:"weightBps"`
	Targets   []TargetInput `json:"targets"`
}

type WindowInput struct {
	StartsOn string      `json:"startsOn"`
	EndsOn   string      `json:"endsOn"`
	Tiers    []TierInput `json:"tiers"`
}

type Input struct {
	Name    string        `json:"name"`
	Windows []WindowInput `json:"windows"`
}

type Output struct {
	ID   string `json:"id"`
	Name string `json:"name"`
}

func (input Input) Validate() error {
	if strings.TrimSpace(input.Name) == "" {
		return platform.FieldError{Field: "name", Message: "is required"}
	}
	return nil
}

func Validate(input Input) error                   { return input.Validate() }
func Authorize(_ platform.Identity, _ Input) error { return nil }

func Steps(ctx context.Context, env factory.Env, input Input) (Output, error) {
	now := env.Clock.Now()
	proj := tables.YieldProjection{
		ID:   "initial",
		Name: input.Name,
	}
	proj.CreatedAt.Time, proj.CreatedAt.Valid = now, true
	stored, err := tables.YieldProjections.Put(ctx, env.Tx, proj, platform.Absent)
	if err != nil {
		return Output{}, err
	}

	if len(input.Windows) == 0 {
		winID := env.NewID()
		tierID := env.NewID()
		targetID := env.NewID()
		win := tables.YieldProjectionWindow{
			ID:           winID,
			ProjectionID: stored.ID,
		}
		win.StartsOn.Time, win.StartsOn.Valid = now, true
		win.EndsOn.Time, win.EndsOn.Valid = now, true
		if _, err := tables.YieldProjectionWindows.Put(ctx, env.Tx, win, platform.Absent); err != nil {
			return Output{}, err
		}
		tier := tables.YieldProjectionTier{
			ID:        tierID,
			WindowID:  winID,
			TierCode:  "standard",
			WeightBps: 10000,
		}
		if _, err := tables.YieldProjectionTiers.Put(ctx, env.Tx, tier, platform.Absent); err != nil {
			return Output{}, err
		}
		target := tables.YieldProjectionTarget{
			ID:          targetID,
			TierID:      tierID,
			TargetCents: 0,
		}
		if _, err := tables.YieldProjectionTargets.Put(ctx, env.Tx, target, platform.Absent); err != nil {
			return Output{}, err
		}
	} else {
		for _, w := range input.Windows {
			startsOn := now
			endsOn := now
			if t, err := time.Parse(time.DateOnly, w.StartsOn); err == nil {
				startsOn = t
			}
			if t, err := time.Parse(time.DateOnly, w.EndsOn); err == nil {
				endsOn = t
			}
			winID := env.NewID()
			win := tables.YieldProjectionWindow{
				ID:           winID,
				ProjectionID: stored.ID,
			}
			win.StartsOn.Time, win.StartsOn.Valid = startsOn, true
			win.EndsOn.Time, win.EndsOn.Valid = endsOn, true
			if _, err := tables.YieldProjectionWindows.Put(ctx, env.Tx, win, platform.Absent); err != nil {
				return Output{}, err
			}
			for _, t := range w.Tiers {
				tierID := env.NewID()
				tier := tables.YieldProjectionTier{
					ID:        tierID,
					WindowID:  winID,
					TierCode:  t.TierCode,
					WeightBps: t.WeightBps,
				}
				if _, err := tables.YieldProjectionTiers.Put(ctx, env.Tx, tier, platform.Absent); err != nil {
					return Output{}, err
				}
				for _, tgt := range t.Targets {
					target := tables.YieldProjectionTarget{
						ID:          env.NewID(),
						TierID:      tierID,
						TargetCents: tgt.TargetCents,
					}
					if _, err := tables.YieldProjectionTargets.Put(ctx, env.Tx, target, platform.Absent); err != nil {
						return Output{}, err
					}
				}
			}
		}
	}

	return Output{
		ID:   stored.ID,
		Name: stored.Name,
	}, nil
}

func Audit(_ Input, output Output) factory.Change {
	return factory.Change{Subject: "yield_projections/" + output.ID}
}
