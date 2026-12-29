// Package guestsegmentsschema implements guest segments schema.
package guestsegmentsschema

import (
	"context"

	"github.com/everything-dies/mechanization-takes-command/factory"
	"github.com/everything-dies/mechanization-takes-command/platform"
)

type Input struct{}
type Output struct {
	Version string   `json:"version"`
	Fields  []string `json:"fields"`
}

func Validate(_ Input) error                       { return nil }
func Authorize(_ platform.Identity, _ Input) error { return nil }

func Steps(_ context.Context, _ factory.Env, _ Input) (Output, error) {
	return Output{Version: "1.0", Fields: []string{"tier", "spend", "nights"}}, nil
}
