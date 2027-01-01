// Package triageguestreview provides contracts.
package triageguestreview

import (
	"context"

	"example.com/hotel-twin/app"
	conciergellm "example.com/hotel-twin/services/concierge-llm"
	"example.com/hotel-twin/store/tables"
	"github.com/everything-dies/mechanization-takes-command/factory"
	"github.com/everything-dies/mechanization-takes-command/platform"
)

type Input struct {
	ReviewID   string `json:"reviewId"`
	ReviewText string `json:"reviewText"`
}

type Output struct{}

type Prepared struct {
	Triage conciergellm.TriageResult
}

func Validate(input Input) error {
	if input.ReviewID == "" {
		return platform.FieldError{Field: "ReviewID", Message: "ReviewID is required"}
	}
	if input.ReviewText == "" {
		return platform.FieldError{Field: "ReviewText", Message: "ReviewText is required"}
	}
	if len(input.ReviewText) > 4000 {
		return platform.FieldError{Field: "ReviewText", Message: "ReviewText exceeds 4000 bytes"}
	}
	return nil
}

func Authorize(caller platform.Identity, input Input) error {
	return nil
}

func Prepare(ctx context.Context, services app.Services, input Input) (Prepared, error) {
	if services.ConciergeLlm == nil {
		return Prepared{}, platform.ErrUnavailable
	}
	triage, err := services.ConciergeLlm.TriageReview(ctx, conciergellm.TriageRequest{
		ReviewID: input.ReviewID,
		Text:     input.ReviewText,
	})
	if err != nil {
		return Prepared{}, err
	}
	return Prepared{Triage: triage}, nil
}

func Process(ctx context.Context, env factory.Env, input Input, prepared Prepared) error {
	_, err := tables.GuestReviewTriages.Put(ctx, env.Tx, tables.GuestReviewTriage{
		Tenant:     env.Caller.Tenant,
		ID:         input.ReviewID,
		ReviewText: input.ReviewText,
		Sentiment:  prepared.Triage.Sentiment,
		Category:   prepared.Triage.Category,
		Priority:   prepared.Triage.Priority,
		Summary:    prepared.Triage.Summary,
	}, platform.Any)
	return err
}

func Audit(input Input, output Output) factory.Change {
	return factory.Change{Subject: "guest-reviews/" + input.ReviewID}
}
