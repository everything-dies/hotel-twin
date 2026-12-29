// Package importtestarmbindings imports test arm bindings from CSV.
package importtestarmbindings

import (
	"bytes"
	"context"
	"slices"
	"strings"
	"unicode/utf8"

	"example.com/hotel-twin/store/tables"
	"github.com/everything-dies/mechanization-takes-command/factory"
	"github.com/everything-dies/mechanization-takes-command/platform"
	"github.com/everything-dies/mechanization-takes-command/store"
)

type Input struct {
	Rows []tables.TestArmBinding
}

type Output struct {
	Imported int `json:"imported"`
}

func Parse(file factory.File, input *Input) error {
	const maxRows = 25000
	rows, err := factory.DecodeTable(bytes.NewReader(file.Data), 10<<20, maxRows+1)
	if err != nil || len(rows) < 2 || !slices.Equal(rows[0], []string{"id", "trial_id", "arm_code", "room_code"}) {
		return platform.FieldError{Field: "file", Message: "expected id,trial_id,arm_code,room_code and 1 to 25000 CSV rows"}
	}
	input.Rows = make([]tables.TestArmBinding, len(rows)-1)
	for i, row := range rows[1:] {
		if len(row) != 4 {
			return platform.FieldError{Field: "file", Message: "each row must contain four fields"}
		}
		id := strings.TrimSpace(row[0])
		trialID := strings.TrimSpace(row[1])
		armCode := strings.TrimSpace(row[2])
		roomCode := strings.TrimSpace(row[3])
		if id == "" || trialID == "" || armCode == "" || roomCode == "" || !utf8.ValidString(id) {
			return platform.FieldError{Field: "file", Message: "all row fields must be non-blank"}
		}
		input.Rows[i] = tables.TestArmBinding{
			ID:       id,
			TrialID:  trialID,
			ArmCode:  armCode,
			RoomCode: roomCode,
		}
	}
	return nil
}

func Validate(input Input) error {
	seen := make(map[string]bool, len(input.Rows))
	for _, row := range input.Rows {
		if seen[row.ID] {
			return platform.FieldError{Field: "file", Message: "binding IDs must be distinct"}
		}
		seen[row.ID] = true
	}
	return nil
}

func Authorize(platform.Identity, Input) error { return nil }

func Steps(ctx context.Context, env factory.Env, input Input) (Output, error) {
	now := env.Clock.Now()
	for i := range input.Rows {
		row := &input.Rows[i]
		row.UpdatedAt.Time, row.UpdatedAt.Valid = now, true
	}
	bindings := tables.TestArmBindings
	err := bindings.Replace(ctx, env.Tx, store.All[tables.TestArmBinding](), input.Rows)
	return Output{Imported: len(input.Rows)}, err
}

func Audit(_ Input, output Output) factory.Change {
	return factory.Change{Subject: "test_arm_bindings", Detail: map[string]any{"imported": output.Imported}}
}
