// Package changecontrolrules implements update control rules singleton.
package changecontrolrules

import (
	"context"
	"encoding/json"
	"errors"

	"example.com/hotel-twin/store/tables"
	"github.com/everything-dies/mechanization-takes-command/factory"
	"github.com/everything-dies/mechanization-takes-command/platform"
)

type Input struct {
	Payload json.RawMessage `json:"payload"`
}

type Output struct {
	ID      string          `json:"id"`
	Payload json.RawMessage `json:"payload"`
}

func (input Input) Validate() error {
	if len(input.Payload) == 0 || string(input.Payload) == "null" {
		return platform.FieldError{Field: "payload", Message: "is required"}
	}
	return nil
}

func Validate(input Input) error                   { return input.Validate() }
func Authorize(_ platform.Identity, _ Input) error { return nil }

func Steps(ctx context.Context, env factory.Env, input Input) (Output, error) {
	row, err := tables.ControlRules.Get(ctx, env.Tx, "default")
	switch {
	case errors.Is(err, platform.ErrNotFound):
		row = tables.ControlRule{
			ID:      "default",
			Payload: input.Payload,
		}
		row.UpdatedAt.Time, row.UpdatedAt.Valid = env.Clock.Now(), true
		if _, putErr := tables.ControlRules.Put(ctx, env.Tx, row, platform.Absent); putErr != nil {
			return Output{}, putErr
		}
	case err != nil:
		return Output{}, err
	default:
		row.Payload = input.Payload
		row.UpdatedAt.Time, row.UpdatedAt.Valid = env.Clock.Now(), true
		if _, putErr := tables.ControlRules.Put(ctx, env.Tx, row, row.Version); putErr != nil {
			return Output{}, putErr
		}
	}
	return Output{
		ID:      "default",
		Payload: json.RawMessage(row.Payload),
	}, nil
}

func Audit(_ Input, output Output) factory.Change {
	return factory.Change{Subject: "control_rules/" + output.ID}
}
