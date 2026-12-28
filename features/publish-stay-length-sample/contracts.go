// Package publishstaylengthsample publishes length samples for each active brand.
package publishstaylengthsample

import (
	"context"
	"strings"

	"example.com/hotel-twin/store/tables"
	"github.com/everything-dies/mechanization-takes-command/factory"
	"github.com/everything-dies/mechanization-takes-command/platform"
)

type Sample struct {
	ID     string `json:"id"`
	Nights int32  `json:"nights"`
}

type Input struct {
	Samples []Sample `json:"samples"`
}

type Output = struct{}

func Validate(input Input) error {
	if len(input.Samples) == 0 {
		return platform.FieldError{Field: "samples", Message: "is required"}
	}
	seen := make(map[string]bool, len(input.Samples))
	for _, sample := range input.Samples {
		if strings.TrimSpace(sample.ID) == "" || seen[sample.ID] || sample.Nights < 1 {
			return platform.FieldError{Field: "samples", Message: "provide distinct IDs and positive nights"}
		}
		seen[sample.ID] = true
	}
	return nil
}

func Authorize(platform.Identity, Input) error { return nil }

func Process(ctx context.Context, env factory.Env, input Input) error {
	for _, sample := range input.Samples {
		row := tables.StayLengthSample{ID: sample.ID, Nights: sample.Nights}
		row.UpdatedAt.Time, row.UpdatedAt.Valid = env.Clock.Now(), true
		if _, err := tables.StayLengthSamples.Put(ctx, env.Tx, row, platform.Any); err != nil {
			return err
		}
	}
	return nil
}

func Audit(input Input, _ Output) factory.Change {
	return factory.Change{Subject: "stay_length_samples", Detail: map[string]any{"count": len(input.Samples)}}
}
