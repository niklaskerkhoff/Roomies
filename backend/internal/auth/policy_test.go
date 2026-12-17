package auth

import (
	"errors"
	"strings"
	"testing"
)

func TestCheckPassword(t *testing.T) {
	tests := []struct {
		name, password, email, displayName string
		want                               error
	}{
		{"good", "lampe-kaktus-7", "anna@example.com", "Anna", nil},
		{"nine characters", "lampe-kak", "", "", ErrPasswordTooShort},
		{"ten characters", "lampe-kakt", "", "", nil},
		{"characters, not bytes", strings.Repeat("ü", 9), "", "", ErrPasswordTooShort},
		{"200 characters", strings.Repeat("ü", 200), "", "", nil},
		{"201 characters", strings.Repeat("ü", 201), "", "", ErrPasswordTooLong},
		{"common", "password123", "", "", ErrPasswordTooCommon},
		{"common in other case", "PassWord123", "", "", ErrPasswordTooCommon},
		{"contains local part", "my-KUCHENFEE-1", "kuchenfee@example.com", "Anna", ErrPasswordTooPersonal},
		{"contains name", "xx-annabell-xx", "a@example.com", "AnnaBell", ErrPasswordTooPersonal},
		{"short names are allowed", "lampe-ben-kaktus", "ben@example.com", "Ben", nil},
		{"the domain does not count", "lampe-example-7", "anna@example.com", "Anna", nil},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if err := CheckPassword(tt.password, tt.email, tt.displayName); !errors.Is(err, tt.want) {
				t.Errorf("got %v, want %v", err, tt.want)
			}
		})
	}
	if n := len(commonPasswordSet()); n != 10000 {
		t.Errorf("%d common passwords", n)
	}
}
