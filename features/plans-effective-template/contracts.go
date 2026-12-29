// Package planseffectivetemplate implements preview of uploaded plan template.
package planseffectivetemplate

import (
	"bytes"
	"context"
	"slices"
	"strconv"
	"strings"
	"unicode/utf8"

	"github.com/everything-dies/mechanization-takes-command/factory"
	"github.com/everything-dies/mechanization-takes-command/platform"
)

type TemplateRow struct {
	RateCode  string `json:"rateCode"`
	Currency  string `json:"currency"`
	BaseCents int64  `json:"baseCents"`
}

type Input struct {
	Rows []TemplateRow
}

type TemplatePreview struct {
	ValidRows  int      `json:"validRows"`
	RateCodes  []string `json:"rateCodes"`
	Currencies []string `json:"currencies"`
}

type Output struct {
	Preview TemplatePreview `json:"preview"`
}

func Parse(file factory.File, input *Input) error {
	const maxRows = 25000
	rows, err := factory.DecodeTable(bytes.NewReader(file.Data), 10<<20, maxRows+1)
	if err != nil || len(rows) < 2 || !slices.Equal(rows[0], []string{"rate_code", "currency", "base_cents"}) {
		return platform.FieldError{Field: "file", Message: "expected rate_code,currency,base_cents and 1 to 25000 CSV rows"}
	}
	input.Rows = make([]TemplateRow, len(rows)-1)
	for i, row := range rows[1:] {
		if len(row) != 3 {
			return platform.FieldError{Field: "file", Message: "each row must contain three fields"}
		}
		code := strings.TrimSpace(row[0])
		curr := strings.TrimSpace(row[1])
		cents, err := strconv.ParseInt(row[2], 10, 64)
		if code == "" || !utf8.ValidString(code) || len(curr) != 3 || err != nil || cents < 0 {
			return platform.FieldError{Field: "file", Message: "invalid row values"}
		}
		input.Rows[i] = TemplateRow{RateCode: code, Currency: curr, BaseCents: cents}
	}
	return nil
}

func Validate(input Input) error {
	if len(input.Rows) == 0 {
		return platform.FieldError{Field: "file", Message: "at least one rate row is required"}
	}
	return nil
}

func Authorize(platform.Identity, Input) error { return nil }

func Steps(_ context.Context, _ factory.Env, input Input) (Output, error) {
	rateCodes := make([]string, 0, len(input.Rows))
	currSet := make(map[string]bool)
	for _, r := range input.Rows {
		rateCodes = append(rateCodes, r.RateCode)
		currSet[r.Currency] = true
	}
	currencies := make([]string, 0, len(currSet))
	for c := range currSet {
		currencies = append(currencies, c)
	}
	slices.Sort(currencies)
	return Output{
		Preview: TemplatePreview{
			ValidRows:  len(input.Rows),
			RateCodes:  rateCodes,
			Currencies: currencies,
		},
	}, nil
}
