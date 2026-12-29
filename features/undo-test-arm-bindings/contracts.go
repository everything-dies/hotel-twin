// Package undotestarmbindings implements copy test arm bindings.
package undotestarmbindings

import (
	"context"
	"strings"

	"example.com/hotel-twin/store/tables"
	"github.com/everything-dies/mechanization-takes-command/factory"
	"github.com/everything-dies/mechanization-takes-command/platform"
	"github.com/everything-dies/mechanization-takes-command/store"
)

type Input struct {
	SourceTrialID string `json:"sourceTrialId"`
	TargetTrialID string `json:"targetTrialId"`
}

type Output struct {
	Copied        int    `json:"copied"`
	SourceTrialID string `json:"sourceTrialId"`
	TargetTrialID string `json:"targetTrialId"`
}

func (input Input) Validate() error {
	if strings.TrimSpace(input.SourceTrialID) == "" {
		return platform.FieldError{Field: "sourceTrialId", Message: "is required"}
	}
	if strings.TrimSpace(input.TargetTrialID) == "" {
		return platform.FieldError{Field: "targetTrialId", Message: "is required"}
	}
	return nil
}

func Validate(input Input) error                   { return input.Validate() }
func Authorize(_ platform.Identity, _ Input) error { return nil }

func Steps(ctx context.Context, env factory.Env, input Input) (Output, error) {
	copyID := input.SourceTrialID + ":" + input.TargetTrialID
	copyRow := tables.TestArmBindingCopy{
		ID:            copyID,
		SourceTrialID: input.SourceTrialID,
		TargetTrialID: input.TargetTrialID,
	}
	copyRow.CopiedAt.Time, copyRow.CopiedAt.Valid = env.Clock.Now(), true
	if _, err := tables.TestArmBindingCopies.Put(ctx, env.Tx, copyRow, platform.Absent); err != nil {
		return Output{}, err
	}

	var sourceBindings []tables.TestArmBinding
	err := tables.TestArmBindings.Each(ctx, env.Tx, store.All(tables.TestArmBindings.C.TrialID.Is(input.SourceTrialID)), func(b tables.TestArmBinding) bool {
		sourceBindings = append(sourceBindings, b)
		return true
	})
	if err != nil {
		return Output{}, err
	}

	now := env.Clock.Now()
	for _, b := range sourceBindings {
		newBinding := tables.TestArmBinding{
			ID:       env.NewID(),
			TrialID:  input.TargetTrialID,
			ArmCode:  b.ArmCode,
			RoomCode: b.RoomCode,
		}
		newBinding.UpdatedAt.Time, newBinding.UpdatedAt.Valid = now, true
		if _, err := tables.TestArmBindings.Put(ctx, env.Tx, newBinding, platform.Absent); err != nil {
			return Output{}, err
		}
	}

	return Output{
		Copied:        len(sourceBindings),
		SourceTrialID: input.SourceTrialID,
		TargetTrialID: input.TargetTrialID,
	}, nil
}

func Audit(_ Input, output Output) factory.Change {
	return factory.Change{Subject: "test_arm_binding_copies/" + output.SourceTrialID + ":" + output.TargetTrialID}
}
