// Package createcontrolplanpledges implements create control plan pledges.
package createcontrolplanpledges

import (
	"context"
	"strings"

	"example.com/hotel-twin/store/tables"
	"github.com/everything-dies/mechanization-takes-command/factory"
	"github.com/everything-dies/mechanization-takes-command/platform"
)

type Pledge struct {
	RoomPoolID string `json:"roomPoolId"`
	RoomsCount int32  `json:"roomsCount"`
}

type Input struct {
	Pledges []Pledge `json:"pledges"`
}

type Output struct {
	IDs []string `json:"ids"`
}

func Validate(input Input) error {
	if len(input.Pledges) == 0 {
		return platform.FieldError{Field: "pledges", Message: "is required"}
	}
	for _, p := range input.Pledges {
		if strings.TrimSpace(p.RoomPoolID) == "" || p.RoomsCount <= 0 {
			return platform.FieldError{Field: "pledges", Message: "each pledge requires a pool and a positive room count"}
		}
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
	var output Output
	for _, p := range input.Pledges {
		row := tables.ControlPlanPledge{ID: env.NewID(), RoomPoolID: p.RoomPoolID, PartnerID: env.Caller.Partner, RoomsCount: p.RoomsCount, Status: "pledged"}
		row.UpdatedAt.Time, row.UpdatedAt.Valid = env.Clock.Now(), true
		if _, err := tables.ControlPlanPledges.Put(ctx, env.Tx, row, platform.Absent); err != nil {
			return Output{}, err
		}
		output.IDs = append(output.IDs, row.ID)
	}
	return output, nil
}

func Audit(_ Input, output Output) factory.Change {
	return factory.Change{Subject: "control_plan_pledges", Detail: map[string]any{"ids": output.IDs}}
}
