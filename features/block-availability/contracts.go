// Package blockavailability signs a completed block's result for one minute.
package blockavailability

import (
	"context"
	"time"

	"example.com/hotel-twin/store/tables"
	"github.com/everything-dies/mechanization-takes-command/factory"
	"github.com/everything-dies/mechanization-takes-command/platform"
)

type Input struct {
	ID string `json:"-" path:"p"`
}

type Output struct {
	Name string `json:"-"`
	URL  string `json:"url"`
}

func Validate(Input) error                     { return nil }
func Authorize(platform.Identity, Input) error { return nil }

func Steps(ctx context.Context, env factory.Env, input Input) (Output, error) {
	block, err := tables.GroupBookingBlocks.Get(ctx, env.Tx, input.ID)
	if err != nil {
		return Output{}, err
	}
	return Output{Name: block.ResultObject}, nil
}

func ReadFiles(ctx context.Context, files platform.ReadFiles, _ Input, out *Output) error {
	link, err := files.SignedURL(ctx, "results", out.Name, time.Minute)
	out.URL = link
	return err
}
