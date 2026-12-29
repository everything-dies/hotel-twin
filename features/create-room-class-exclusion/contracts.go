// Package createroomclassexclusion implements create room class exclusion.
package createroomclassexclusion

import (
	"context"
	"encoding/json"
	"strings"

	"example.com/hotel-twin/store/tables"
	"github.com/everything-dies/mechanization-takes-command/factory"
	"github.com/everything-dies/mechanization-takes-command/platform"
)

type Input struct {
	Name    string          `json:"name"`
	Payload json.RawMessage `json:"payload"`
}

type Output struct {
	ID        string          `json:"id"`
	Name      string          `json:"name"`
	VersionID string          `json:"versionId"`
	Revision  int32           `json:"revision"`
	Payload   json.RawMessage `json:"payload"`
}

func (input Input) Validate() error {
	if strings.TrimSpace(input.Name) == "" {
		return platform.FieldError{Field: "name", Message: "is required"}
	}
	if len(input.Payload) == 0 || string(input.Payload) == "null" {
		return platform.FieldError{Field: "payload", Message: "is required"}
	}
	return nil
}

func Validate(input Input) error                   { return input.Validate() }
func Authorize(_ platform.Identity, _ Input) error { return nil }

func Steps(ctx context.Context, env factory.Env, input Input) (Output, error) {
	id := env.NewID()
	verID := env.NewID()
	now := env.Clock.Now()

	parent := tables.RoomClassExclusion{
		ID:   id,
		Name: input.Name,
	}
	parent.UpdatedAt.Time, parent.UpdatedAt.Valid = now, true
	storedParent, err := tables.RoomClassExclusions.Put(ctx, env.Tx, parent, platform.Absent)
	if err != nil {
		return Output{}, err
	}

	version := tables.RoomClassExclusionVersion{
		ID:          verID,
		ExclusionID: id,
		Revision:    1,
		Payload:     input.Payload,
	}
	version.CreatedAt.Time, version.CreatedAt.Valid = now, true
	if _, err := tables.RoomClassExclusionVersions.Put(ctx, env.Tx, version, platform.Absent); err != nil {
		return Output{}, err
	}

	storedParent.CurrentVersionID.String, storedParent.CurrentVersionID.Valid = verID, true
	storedParent.UpdatedAt.Time, storedParent.UpdatedAt.Valid = now, true
	if _, err := tables.RoomClassExclusions.Put(ctx, env.Tx, storedParent, storedParent.Version); err != nil {
		return Output{}, err
	}

	return Output{
		ID:        id,
		Name:      input.Name,
		VersionID: verID,
		Revision:  1,
		Payload:   input.Payload,
	}, nil
}

func Audit(_ Input, output Output) factory.Change {
	return factory.Change{Subject: "room_class_exclusions/" + output.ID}
}
