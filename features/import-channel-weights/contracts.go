// Package importchannelweights saves a brand's channel weights from a CSV file.
package importchannelweights

import (
	"bytes"
	"context"
	"slices"
	"strconv"
	"strings"
	"unicode/utf8"

	"example.com/hotel-twin/store/tables"
	"github.com/everything-dies/mechanization-takes-command/factory"
	"github.com/everything-dies/mechanization-takes-command/platform"
)

type Input struct {
	Rows []tables.ChannelWeight
}

type Output struct {
	Imported int `json:"imported"`
}

func Parse(file factory.File, input *Input) error {
	const maxRows = 25000
	rows, err := factory.DecodeTable(bytes.NewReader(file.Data), 10<<20, maxRows+1)
	if err != nil || len(rows) < 2 || !slices.Equal(rows[0], []string{"channel_code", "weight_bps"}) {
		return platform.FieldError{Field: "file", Message: "expected channel_code,weight_bps and 1 to 25000 CSV rows"}
	}
	input.Rows = make([]tables.ChannelWeight, len(rows)-1)
	for i, row := range rows[1:] {
		if len(row) != 2 {
			return platform.FieldError{Field: "file", Message: "each row must contain two fields"}
		}
		code := strings.TrimSpace(row[0])
		weight, err := strconv.ParseInt(row[1], 10, 32)
		if code == "" || !utf8.ValidString(code) || strings.ContainsRune(code, 0) || err != nil || weight < 0 || weight > 10000 {
			return platform.FieldError{Field: "file", Message: "each row needs a channel code and a weight from 0 to 10000"}
		}
		input.Rows[i] = tables.ChannelWeight{ID: code, ChannelCode: code, WeightBps: int32(weight)}
	}
	return nil
}

func Validate(input Input) error {
	seen := make(map[string]bool, len(input.Rows))
	for _, row := range input.Rows {
		if seen[row.ChannelCode] {
			return platform.FieldError{Field: "file", Message: "channel codes must be distinct"}
		}
		seen[row.ChannelCode] = true
	}
	return nil
}

func Authorize(platform.Identity, Input) error { return nil }

func Steps(ctx context.Context, env factory.Env, input Input) (Output, error) {
	now := env.Clock.Now()
	codes := make([]string, len(input.Rows))
	for i := range input.Rows {
		row := &input.Rows[i]
		codes[i] = row.ChannelCode
		row.UpdatedAt.Time, row.UpdatedAt.Valid = now, true
	}
	weights := tables.ChannelWeights
	err := weights.Replace(ctx, env.Tx, weights.C.ChannelCode.In(codes...), input.Rows)
	return Output{Imported: len(input.Rows)}, err
}

func Audit(_ Input, output Output) factory.Change {
	return factory.Change{Subject: "channel_weights", Detail: map[string]any{"imported": output.Imported}}
}
