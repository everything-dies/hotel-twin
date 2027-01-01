// Package listingimpressions provides the client interface.
package listingimpressions

import "context"

type Client interface {
	Record(ctx context.Context, tenant string, listingID string, views int64) error
}
