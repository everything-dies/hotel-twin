// Package showstaylengthbandexception implements show stay length band exception.
package showstaylengthbandexception

import (
	"context"

	"example.com/hotel-twin/store/tables"
	"github.com/everything-dies/mechanization-takes-command/factory"
	"github.com/everything-dies/mechanization-takes-command/platform"
)

type Input struct{}
type Resource = tables.StayLengthBandException

type Output struct {
	ID     string `json:"id"`
	BandID string `json:"bandId"`
	Code   string `json:"code"`
	Reason string `json:"reason"`
}

func Validate(_ Input) error                                   { return nil }
func Authorize(_ platform.Identity, _ Resource, _ Input) error { return nil }

func Steps(_ context.Context, _ factory.Env, row Resource, _ Input) (Output, error) {
	return Output{
		ID:     row.ID,
		BandID: row.BandID,
		Code:   row.Code,
		Reason: row.Reason,
	}, nil
}
