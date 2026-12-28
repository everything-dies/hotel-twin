// Package estimateboard updates board amounts in the submitted order.
package estimateboard

import (
	"context"
	"errors"
	"strings"

	"example.com/hotel-twin/store/tables"
	"github.com/everything-dies/mechanization-takes-command/factory"
	"github.com/everything-dies/mechanization-takes-command/platform"
)

type Item struct {
	ID         string `json:"id"`
	BoardCents int64  `json:"boardCents"`
}

type Input struct {
	Items []Item `json:"items"`
}

type Outcome struct {
	ID     string `json:"id"`
	Status string `json:"status"`
}

type Result []Outcome

func Validate(input Input) error {
	if len(input.Items) == 0 {
		return platform.FieldError{Field: "items", Message: "is required"}
	}
	seen := make(map[string]bool, len(input.Items))
	for _, item := range input.Items {
		if strings.TrimSpace(item.ID) == "" || seen[item.ID] || item.BoardCents < 0 {
			return platform.FieldError{Field: "items", Message: "provide distinct IDs and nonnegative amounts"}
		}
		seen[item.ID] = true
	}
	return nil
}

func Authorize(platform.Identity, Input) error { return nil }

func Process(ctx context.Context, env factory.Env, input Input) (Result, error) {
	result := make(Result, len(input.Items))
	for i, item := range input.Items {
		row, err := tables.RoomUpgradeOptions.Get(ctx, env.Tx, item.ID)
		if errors.Is(err, platform.ErrNotFound) {
			result[i] = Outcome{ID: item.ID, Status: "missing"}
			continue
		}
		if err != nil {
			return nil, err
		}
		row.BoardCents = item.BoardCents
		row.UpdatedAt.Time = env.Clock.Now()
		if _, err := tables.RoomUpgradeOptions.Put(ctx, env.Tx, row, row.Version); err != nil {
			return nil, err
		}
		result[i] = Outcome{ID: item.ID, Status: "saved"}
	}
	return result, nil
}

func Audit(_ Input, result Result) factory.Change {
	return factory.Change{Subject: "room_upgrade_options", Detail: map[string]any{"items": result}}
}
