// Package portalcontrolplanpledgesimports validates control plan pledge imports for partner.
package portalcontrolplanpledgesimports

import (
	"context"
	"strings"

	"github.com/everything-dies/mechanization-takes-command/factory"
	"github.com/everything-dies/mechanization-takes-command/platform"
)

type ImportPledgeItem struct {
	RoomPoolID string `json:"roomPoolId"`
	RoomsCount int32  `json:"roomsCount"`
}

type Input struct {
	Pledges []ImportPledgeItem `json:"pledges"`
}

type Output struct {
	ValidCount int   `json:"validCount"`
	TotalRooms int32 `json:"totalRooms"`
}

func Validate(input Input) error {
	if len(input.Pledges) == 0 {
		return platform.FieldError{Field: "pledges", Message: "is required"}
	}
	for _, p := range input.Pledges {
		if strings.TrimSpace(p.RoomPoolID) == "" || p.RoomsCount <= 0 {
			return platform.FieldError{Field: "pledges", Message: "each pledge requires a pool and positive rooms count"}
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

func Steps(_ context.Context, _ factory.Env, input Input) (Output, error) {
	var total int32
	for _, p := range input.Pledges {
		total += p.RoomsCount
	}
	return Output{ValidCount: len(input.Pledges), TotalRooms: total}, nil
}
