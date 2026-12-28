// Package deletetestarmbindings removes selected room assignments.
package deletetestarmbindings

import (
	"context"
	"encoding/json"
	"strings"

	"example.com/hotel-twin/store/tables"
	"github.com/everything-dies/mechanization-takes-command/factory"
	"github.com/everything-dies/mechanization-takes-command/platform"
)

type Input struct{ IDs []string }

func (input *Input) UnmarshalJSON(data []byte) error {
	return json.Unmarshal(data, &input.IDs)
}

type Output struct {
	Deleted int64 `json:"deleted"`
}

func Validate(input Input) error {
	if len(input.IDs) == 0 {
		return platform.FieldError{Field: "ids", Message: "provide at least one ID"}
	}
	for _, id := range input.IDs {
		if strings.TrimSpace(id) == "" {
			return platform.FieldError{Field: "ids", Message: "IDs must not be blank"}
		}
	}
	return nil
}

func Authorize(platform.Identity, Input) error { return nil }

func Steps(ctx context.Context, env factory.Env, input Input) (Output, error) {
	bindings := tables.TestArmBindings
	filter := bindings.C.ID.In(input.IDs...)
	count, err := bindings.Count(ctx, env.Tx, filter)
	if err != nil {
		return Output{}, err
	}
	err = bindings.DeleteWhere(ctx, env.Tx, filter)
	return Output{Deleted: count}, err
}

func Audit(_ Input, out Output) factory.Change {
	return factory.Change{Subject: "test_arm_bindings", Detail: map[string]any{"deleted": out.Deleted}}
}
