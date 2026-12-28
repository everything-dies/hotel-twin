// Package resendroompoolinvites replays a brand's original invitation deliveries.
package resendroompoolinvites

import (
	"context"
	"strings"

	"github.com/everything-dies/mechanization-takes-command/factory"
	"github.com/everything-dies/mechanization-takes-command/platform"
)

type Input struct {
	DeliveryIDs []string `json:"deliveryIds"`
	Reason      string   `json:"reason"`
}

type Output = struct{}

func Validate(input Input) error {
	if len(input.DeliveryIDs) == 0 || len(input.DeliveryIDs) > 1000 {
		return platform.FieldError{Field: "deliveryIds", Message: "provide 1 to 1000 deliveries"}
	}
	if strings.TrimSpace(input.Reason) == "" {
		return platform.FieldError{Field: "reason", Message: "is required"}
	}
	return nil
}

func Authorize(platform.Identity, Input) error { return nil }

func Same(input Input) any { return input }

func Process(_ context.Context, env factory.Env, input Input) error {
	return env.Replay(input.DeliveryIDs)
}

func Audit(input Input, _ Output) factory.Change {
	return factory.Change{Detail: map[string]any{"reason": strings.TrimSpace(input.Reason)}}
}
