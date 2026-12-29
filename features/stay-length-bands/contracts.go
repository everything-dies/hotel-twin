// Package staylengthbands implements stay length bands from table or file.
package staylengthbands

import (
	"context"
	"encoding/json"
	"io"

	"example.com/hotel-twin/flags"
	"example.com/hotel-twin/store/tables"
	"github.com/everything-dies/mechanization-takes-command/factory"
	"github.com/everything-dies/mechanization-takes-command/platform"
	"github.com/everything-dies/mechanization-takes-command/store"
)

type Input struct{}

type Band struct {
	ID        string `json:"id"`
	Label     string `json:"label"`
	MinNights int32  `json:"minNights"`
	MaxNights int32  `json:"maxNights"`
	Active    bool   `json:"active"`
}

type Output struct {
	Source      string `json:"source"`
	Bands       []Band `json:"bands"`
	DefaultData string `json:"defaultData,omitempty"`
}

func Validate(_ Input) error                       { return nil }
func Authorize(_ platform.Identity, _ Input) error { return nil }

func Steps(ctx context.Context, env factory.Env, _ Input) (Output, error) {
	if env.Flags.On(flags.StayLengthBandsFromTable) {
		c := tables.StayLengthBands.C
		rows, err := tables.StayLengthBands.Find(ctx, env.Tx, store.All[tables.StayLengthBand](), c.ID.Up())
		if err != nil {
			return Output{}, err
		}
		bands := make([]Band, len(rows))
		for i, r := range rows {
			bands[i] = Band{
				ID:        r.ID,
				Label:     r.Label,
				MinNights: r.MinNights,
				MaxNights: r.MaxNights,
				Active:    r.Active,
			}
		}
		return Output{Source: "table", Bands: bands}, nil
	}
	return Output{Source: "templates", Bands: []Band{}}, nil
}

func ReadFiles(ctx context.Context, files platform.ReadFiles, _ Input, out *Output) error {
	if out.Source != "templates" {
		return nil
	}
	reader, _, err := files.Open(ctx, "templates", "stay-length-bands.json")
	if err != nil {
		return nil
	}
	defer func() { _ = reader.Close() }()
	const limit = 10 << 20
	data, err := io.ReadAll(io.LimitReader(reader, limit+1))
	if err != nil {
		return err
	}
	out.DefaultData = string(data)
	var fileBands []Band
	if err := json.Unmarshal(data, &fileBands); err == nil {
		out.Bands = fileBands
	}
	return nil
}
