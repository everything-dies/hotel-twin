// Package publishvoucherterms imports terms with a shared start date.
package publishvoucherterms

import (
	"bytes"
	"context"
	"slices"
	"strings"
	"time"
	"unicode/utf8"

	"example.com/hotel-twin/store/tables"
	"github.com/everything-dies/mechanization-takes-command/factory"
	"github.com/everything-dies/mechanization-takes-command/platform"
)

type Input struct {
	ValidFrom string               `form:"validFrom" json:"validFrom"`
	Rows      []tables.VoucherTerm `json:"-"`
}

type Output = struct{}

func Parse(file factory.File, input *Input) error {
	from, err := time.Parse(time.DateOnly, input.ValidFrom)
	if err != nil {
		return platform.FieldError{Field: "validFrom", Message: "use YYYY-MM-DD"}
	}
	rows, err := factory.DecodeTable(bytes.NewReader(file.Data), 10<<20, 25001)
	if err != nil || len(rows) < 2 || !slices.Equal(rows[0], []string{"code", "terms_text", "valid_to"}) {
		return platform.FieldError{Field: "file", Message: "expected code,terms_text,valid_to and 1 to 25000 rows"}
	}
	input.Rows = make([]tables.VoucherTerm, len(rows)-1)
	seen := make(map[string]bool, len(input.Rows))
	for i, fields := range rows[1:] {
		if len(fields) != 3 {
			return platform.FieldError{Field: "file", Message: "expected three columns"}
		}
		code, terms := strings.TrimSpace(fields[0]), strings.TrimSpace(fields[1])
		to, err := time.Parse(time.DateOnly, fields[2])
		if err != nil || to.Before(from) || code == "" || seen[code] || terms == "" || !utf8.ValidString(code+terms) || strings.ContainsRune(code+terms, 0) {
			return platform.FieldError{Field: "file", Message: "provide distinct codes, terms and a valid end date"}
		}
		seen[code] = true
		row := tables.VoucherTerm{ID: code, Code: code, TermsText: terms}
		row.ValidFrom.Time, row.ValidFrom.Valid = from, true
		row.ValidTo.Time, row.ValidTo.Valid = to, true
		input.Rows[i] = row
	}
	return nil
}

func Validate(Input) error                     { return nil }
func Authorize(platform.Identity, Input) error { return nil }

func Process(ctx context.Context, env factory.Env, input Input) error {
	for _, row := range input.Rows {
		row.UpdatedAt.Time, row.UpdatedAt.Valid = env.Clock.Now(), true
		if _, err := tables.VoucherTerms.Put(ctx, env.Tx, row, platform.Any); err != nil {
			return err
		}
	}
	return nil
}

func Audit(input Input, _ Output) factory.Change {
	return factory.Change{Subject: "voucher_terms", Detail: map[string]any{"validFrom": input.ValidFrom, "count": len(input.Rows)}}
}
