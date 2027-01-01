// Package conciergellm provides the client interface.
package conciergellm

import "context"

type TriageRequest struct {
	Key      string
	ReviewID string
	Text     string
}

type TriageResult struct {
	Sentiment string
	Category  string
	Priority  string
	Summary   string
}

type Client interface {
	TriageReview(ctx context.Context, req TriageRequest) (TriageResult, error)
}
