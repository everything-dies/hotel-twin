// Package listtrialshistory implements trials history list.
package listtrialshistory

import (
	"context"

	"github.com/everything-dies/mechanization-takes-command/factory"
	"github.com/everything-dies/mechanization-takes-command/platform"
)

type Input struct{}
type Output struct {
	History []string `json:"history"`
}

func Validate(_ Input) error                       { return nil }
func Authorize(_ platform.Identity, _ Input) error { return nil }

func Steps(_ context.Context, _ factory.Env, _ Input) (Output, error) {
	return Output{History: []string{}}, nil
}
