// Package effectiverates reads a plan's rate text.
package effectiverates

import (
	"context"
	"io"
	"unicode/utf8"

	"example.com/hotel-twin/store/tables"
	"github.com/everything-dies/mechanization-takes-command/factory"
	"github.com/everything-dies/mechanization-takes-command/platform"
)

type Input struct {
	ID string `json:"-" path:"p"`
}

type Output struct {
	Name string `json:"-"`
	Text string `json:"text"`
}

func Validate(Input) error                     { return nil }
func Authorize(platform.Identity, Input) error { return nil }

func Steps(ctx context.Context, env factory.Env, input Input) (Output, error) {
	plan, err := tables.Plans.Get(ctx, env.Tx, input.ID)
	if err != nil {
		return Output{}, err
	}
	if plan.EffectiveRatesRef.String == "" {
		return Output{}, platform.ErrNotFound
	}
	return Output{Name: plan.EffectiveRatesRef.String}, nil
}

func ReadFiles(ctx context.Context, files platform.ReadFiles, _ Input, out *Output) error {
	reader, _, err := files.Open(ctx, "templates", out.Name)
	if err != nil {
		return err
	}
	defer func() { _ = reader.Close() }()
	const limit = 10 << 20
	data, err := io.ReadAll(io.LimitReader(reader, limit+1))
	if err != nil {
		return err
	}
	if len(data) > limit || !utf8.Valid(data) {
		return platform.ErrRejected
	}
	out.Text = string(data)
	return nil
}
