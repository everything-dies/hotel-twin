// Package listpropertyrefundpolicies lists property refund policies.
package listpropertyrefundpolicies

import (
	"context"

	"example.com/hotel-twin/store/tables"
	"github.com/everything-dies/mechanization-takes-command/factory"
	"github.com/everything-dies/mechanization-takes-command/platform"
	"github.com/everything-dies/mechanization-takes-command/store"
)

type Input struct{}

type PolicyItem struct {
	ID           string `json:"id"`
	PropertyCode string `json:"propertyCode"`
	PolicyCode   string `json:"policyCode"`
	IsDefault    bool   `json:"isDefault"`
}

type Output struct {
	Policies  []PolicyItem `json:"policies"`
	Truncated bool         `json:"truncated"`
}

func Validate(Input) error                     { return nil }
func Authorize(platform.Identity, Input) error { return nil }

func Steps(ctx context.Context, env factory.Env, _ Input) (Output, error) {
	c := tables.PropertyRefundPolicies.C
	policies, err := tables.PropertyRefundPolicies.Find(ctx, env.Tx, store.All[tables.PropertyRefundPolicy](), c.PropertyCode.Up(), c.PolicyCode.Up())
	if err != nil {
		return Output{}, err
	}
	truncated := len(policies) > 200
	if truncated {
		policies = policies[:200]
	}
	out := make([]PolicyItem, len(policies))
	for i, p := range policies {
		out[i] = PolicyItem{
			ID:           p.ID,
			PropertyCode: p.PropertyCode,
			PolicyCode:   p.PolicyCode,
			IsDefault:    p.IsDefault,
		}
	}
	return Output{Policies: out, Truncated: truncated}, nil
}
