// Package showcontrolrules implements show control rules singleton.
package showcontrolrules

import (
	"context"
	"encoding/json"

	"example.com/hotel-twin/store/tables"
	"github.com/everything-dies/mechanization-takes-command/factory"
	"github.com/everything-dies/mechanization-takes-command/platform"
)

type Input struct{}

type Output struct {
	ID      string          `json:"id"`
	Payload json.RawMessage `json:"payload"`
}

func Validate(_ Input) error                       { return nil }
func Authorize(_ platform.Identity, _ Input) error { return nil }

func Steps(ctx context.Context, env factory.Env, _ Input) (Output, error) {
	row, err := tables.ControlRules.Get(ctx, env.Tx, "default")
	if err != nil {
		return Output{}, err
	}
	return Output{
		ID:      row.ID,
		Payload: json.RawMessage(row.Payload),
	}, nil
}
