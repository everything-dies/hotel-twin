// Package listingimpressions provides the impressions client.
package listingimpressions

import (
	"context"
	"errors"

	listingimpressions "example.com/hotel-twin/services/listing-impressions"
	mtccoalesce "github.com/everything-dies/mtc-coalesce"
)

var _ listingimpressions.Client = (*Adapter)(nil)

type Adapter struct {
	Coalescer *mtccoalesce.Coalescer[int64]
}

func New(c *mtccoalesce.Coalescer[int64]) *Adapter {
	return &Adapter{Coalescer: c}
}

func (a *Adapter) Record(ctx context.Context, tenant string, listingID string, views int64) error {
	if a == nil || a.Coalescer == nil {
		return errors.New("listing impressions coalescer is not configured")
	}
	return a.Coalescer.Record(ctx, tenant, listingID, views)
}
