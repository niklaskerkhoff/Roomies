package httpapi

import (
	"fmt"
	"strings"
	"time"
	"unicode"
	"unicode/utf8"

	"github.com/oapi-codegen/nullable"
	openapi "github.com/oapi-codegen/runtime/types"
)

// null converts a pointer to the generated representation of a nullable field.
func null[T any](p *T) nullable.Nullable[T] {
	if p == nil {
		return nullable.NewNullNullable[T]()
	}
	return nullable.NewNullableWithValue(*p)
}

// patchNull applies a nullable PATCH field: absent keeps the old value, null clears it.
func patchNull[T any](old *T, field nullable.Nullable[T]) *T {
	switch {
	case !field.IsSpecified():
		return old
	case field.IsNull():
		return nil
	}
	v := field.MustGet()
	return &v
}

func date(t time.Time) openapi.Date { return openapi.Date{Time: t} }

func datePtr(t *time.Time) *openapi.Date {
	if t == nil {
		return nil
	}
	return &openapi.Date{Time: *t}
}

func timePtr(d *openapi.Date) *time.Time {
	if d == nil {
		return nil
	}
	return &d.Time
}

func or[T any](p *T, fallback T) T {
	if p == nil {
		return fallback
	}
	return *p
}

// cleanText trims a required, single text field and checks its length.
func cleanText(field, value string, maxLen int) (string, error) {
	value = strings.TrimSpace(value)
	if value == "" || utf8.RuneCountInString(value) > maxLen {
		return "", invalid(fmt.Sprintf("%s must have 1 to %d characters", field, maxLen))
	}
	if strings.ContainsFunc(value, unicode.IsControl) {
		return "", invalid(field + " must not contain control characters")
	}
	return value, nil
}

func inRange(field string, v, lo, hi int) error {
	if v < lo || v > hi {
		return invalid(fmt.Sprintf("%s must be between %d and %d", field, lo, hi))
	}
	return nil
}

func ptr[T any](v T) *T { return &v }
