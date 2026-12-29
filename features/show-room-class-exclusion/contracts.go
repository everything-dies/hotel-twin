// Package showroomclassexclusion implements show room class exclusion with current version.
package showroomclassexclusion

import (
	"context"
	"encoding/json"

	"example.com/hotel-twin/store/tables"
	"github.com/everything-dies/mechanization-takes-command/factory"
	"github.com/everything-dies/mechanization-takes-command/platform"
)

type Input struct{}
type Resource = tables.RoomClassExclusion

type Output struct {
	ID        string          `json:"id"`
	Name      string          `json:"name"`
	VersionID string          `json:"versionId,omitempty"`
	Revision  int32           `json:"revision,omitempty"`
	Payload   json.RawMessage `json:"payload,omitempty"`
}

func Validate(_ Input) error                                   { return nil }
func Authorize(_ platform.Identity, _ Resource, _ Input) error { return nil }

func Steps(ctx context.Context, env factory.Env, row Resource, _ Input) (Output, error) {
	output := Output{
		ID:   row.ID,
		Name: row.Name,
	}
	if row.CurrentVersionID.Valid && row.CurrentVersionID.String != "" {
		ver, err := tables.RoomClassExclusionVersions.Get(ctx, env.Tx, row.CurrentVersionID.String)
		if err == nil {
			output.VersionID = ver.ID
			output.Revision = ver.Revision
			if len(ver.Payload) > 0 {
				output.Payload = json.RawMessage(ver.Payload)
			}
		}
	}
	return output, nil
}
