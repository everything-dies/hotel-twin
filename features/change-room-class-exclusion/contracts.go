// Package changeroomclassexclusion implements change room class exclusion.
package changeroomclassexclusion

import (
	"context"
	"encoding/json"
	"strings"

	"example.com/hotel-twin/store/tables"
	"github.com/everything-dies/mechanization-takes-command/factory"
	"github.com/everything-dies/mechanization-takes-command/platform"
	"github.com/everything-dies/mechanization-takes-command/store"
)

type Input struct {
	Name    string          `json:"name"`
	Payload json.RawMessage `json:"payload"`
}

type Resource = tables.RoomClassExclusion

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

func Validate(input Input) error                               { return input.Validate() }
func Authorize(_ platform.Identity, _ Resource, _ Input) error { return nil }

func Apply(ctx context.Context, env factory.Env, row Resource, input Input) (Resource, Output, error) {
	var maxRev int32
	err := tables.RoomClassExclusionVersions.Each(ctx, env.Tx, store.All(tables.RoomClassExclusionVersions.C.ExclusionID.Is(row.ID)), func(v tables.RoomClassExclusionVersion) bool {
		if v.Revision > maxRev {
			maxRev = v.Revision
		}
		return true
	})
	if err != nil {
		return row, Output{}, err
	}

	newRev := maxRev + 1
	verID := env.NewID()
	now := env.Clock.Now()

	version := tables.RoomClassExclusionVersion{
		ID:          verID,
		ExclusionID: row.ID,
		Revision:    newRev,
		Payload:     input.Payload,
	}
	version.CreatedAt.Time, version.CreatedAt.Valid = now, true
	if _, err := tables.RoomClassExclusionVersions.Put(ctx, env.Tx, version, platform.Absent); err != nil {
		return row, Output{}, err
	}

	row.Name = input.Name
	row.CurrentVersionID.String, row.CurrentVersionID.Valid = verID, true
	row.UpdatedAt.Time, row.UpdatedAt.Valid = now, true

	return row, Output{
		ID:        row.ID,
		Name:      row.Name,
		VersionID: verID,
		Revision:  newRev,
		Payload:   input.Payload,
	}, nil
}
