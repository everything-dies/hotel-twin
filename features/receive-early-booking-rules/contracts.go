// Package receiveearlybookingrules implements receive early booking rules.
package receiveearlybookingrules

import (
	"context"
	"encoding/json"
	"strings"

	"example.com/hotel-twin/store/tables"
	"github.com/everything-dies/mechanization-takes-command/factory"
	"github.com/everything-dies/mechanization-takes-command/platform"
)

type Event struct {
	Tenant    string          `json:"tenant"`
	ID        string          `json:"id"`
	SourceKey string          `json:"sourceKey"`
	Payload   json.RawMessage `json:"payload"`
}

func Tenant(event Event) (string, error) {
	if strings.TrimSpace(event.Tenant) == "" || strings.TrimSpace(event.ID) == "" {
		return "", platform.FieldError{Field: "event", Message: "tenant and id are required"}
	}
	return event.Tenant, nil
}

func Identify(event Event) string { return event.ID }

func Handle(ctx context.Context, env factory.Env, event Event) error {
	if strings.TrimSpace(event.SourceKey) == "" || len(event.Payload) == 0 || string(event.Payload) == "null" {
		return factory.ErrMalformed
	}
	snapshot := tables.EarlyBookingFeedSnapshot{ID: env.NewID(), SourceKey: event.SourceKey, Payload: event.Payload}
	snapshot.ReceivedAt.Time, snapshot.ReceivedAt.Valid = env.Clock.Now(), true
	if _, err := tables.EarlyBookingFeedSnapshots.Put(ctx, env.Tx, snapshot, platform.Absent); err != nil {
		return err
	}
	latest := tables.EarlyBookingLatestSnapshot{ID: event.SourceKey, SourceKey: event.SourceKey, SnapshotID: snapshot.ID, Payload: event.Payload, UpdatedAt: snapshot.ReceivedAt}
	_, err := tables.EarlyBookingLatestSnapshots.Put(ctx, env.Tx, latest, platform.Any)
	return err
}

func Audit(event Event) factory.Change {
	return factory.Change{Subject: "early_booking_latest_snapshots/" + event.SourceKey}
}
