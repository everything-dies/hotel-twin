// Package plan shares rate validation and keyed synchronization across plan writes.
package plan

import (
	"context"
	"crypto/sha256"
	"encoding/json"
	"fmt"
	"strings"

	"example.com/hotel-twin/app"
	syncplan "example.com/hotel-twin/services/plan-sync/client"
	"example.com/hotel-twin/store/tables"
	"github.com/everything-dies/mechanization-takes-command/factory"
	"github.com/everything-dies/mechanization-takes-command/platform"
)

type RateCode struct {
	Code      string `json:"code"`
	Currency  string `json:"currency"`
	BaseCents int64  `json:"baseCents"`
}

func ValidateRates(rates []RateCode) error {
	if len(rates) == 0 {
		return platform.FieldError{Field: "rateCodes", Message: "is required"}
	}
	seen := make(map[string]bool, len(rates))
	for _, rate := range rates {
		if strings.TrimSpace(rate.Code) == "" || seen[rate.Code] || strings.TrimSpace(rate.Currency) == "" || rate.BaseCents < 0 {
			return platform.FieldError{Field: "rateCodes", Message: "requires distinct codes, currencies and nonnegative rates"}
		}
		seen[rate.Code] = true
	}
	return nil
}

func Hash(codes []RateCode) (string, error) {
	rates, err := json.Marshal(codes)
	if err != nil {
		return "", err
	}
	return fmt.Sprintf("%x", sha256.Sum256(rates)), nil
}

func Sync(ctx context.Context, services app.Services, key, tenant, status, hash string) (string, error) {
	if services.PlanSync == nil {
		return "", platform.ErrUnavailable
	}
	response, err := services.PlanSync.UpsertPlanState(ctx, &syncplan.UpsertPlanStateReq{
		Tenant: tenant, Status: status, RateCodeHash: hash,
	}, syncplan.UpsertPlanStateParams{ID: key, IdempotencyKey: key})
	if err != nil {
		return "", err
	}
	result, ok := response.(*syncplan.UpsertPlanStateOK)
	if !ok {
		return "", platform.ErrUnavailable
	}
	return result.ExternalId, nil
}

func Undo(ctx context.Context, services app.Services, key string) error {
	if services.PlanSync == nil {
		return platform.ErrUnavailable
	}
	_, err := services.PlanSync.DeletePlanState(ctx, syncplan.DeletePlanStateParams{ID: key, IdempotencyKey: key})
	return err
}

func InsertRates(ctx context.Context, env factory.Env, row tables.Plan, rates []RateCode) error {
	for _, rate := range rates {
		child := tables.PlanRateCode{ID: env.NewID(), PlanID: row.ID, Code: rate.Code, Currency: rate.Currency, BaseCents: rate.BaseCents, UpdatedAt: row.UpdatedAt}
		if _, err := tables.PlanRateCodes.Put(ctx, env.Tx, child, platform.Absent); err != nil {
			return err
		}
	}
	return nil
}
