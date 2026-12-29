// Package portalroompoolcontrolplanforecasts reads room pool control plan forecasts for partner.
package portalroompoolcontrolplanforecasts

import (
	"context"
	"strings"

	"example.com/hotel-twin/store/tables"
	"github.com/everything-dies/mechanization-takes-command/factory"
	"github.com/everything-dies/mechanization-takes-command/platform"
)

type Input struct {
	RoomPoolID string `json:"-" path:"p"`
}

type ForecastItem struct {
	PledgeID   string `json:"pledgeId"`
	RoomsCount int32  `json:"roomsCount"`
	Status     string `json:"status"`
}

type Output struct {
	RoomPoolID string         `json:"roomPoolId"`
	Forecasts  []ForecastItem `json:"forecasts"`
}

func Validate(input Input) error {
	if strings.TrimSpace(input.RoomPoolID) == "" {
		return platform.FieldError{Field: "p", Message: "room pool ID is required"}
	}
	return nil
}

func Authorize(caller platform.Identity, _ Input) error {
	if caller.Partner == "" {
		return factory.Forbidden("partner identity is required")
	}
	return nil
}

func Steps(ctx context.Context, env factory.Env, input Input) (Output, error) {
	c := tables.ControlPlanPledges.C
	rows, err := tables.ControlPlanPledges.Find(ctx, env.Tx, c.RoomPoolID.Is(input.RoomPoolID), c.ID.Up())
	if err != nil {
		return Output{}, err
	}
	items := make([]ForecastItem, len(rows))
	for i, r := range rows {
		items[i] = ForecastItem{
			PledgeID:   r.ID,
			RoomsCount: r.RoomsCount,
			Status:     r.Status,
		}
	}
	return Output{RoomPoolID: input.RoomPoolID, Forecasts: items}, nil
}
