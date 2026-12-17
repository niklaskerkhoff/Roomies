package auth

import (
	_ "embed"
	"strings"
	"sync"
	"unicode/utf8"
)

const (
	minPasswordLen = 10
	maxPasswordLen = 200
	// Shorter names and local parts would forbid too many good passwords.
	minPersonalLen = 4
)

// The 10,000 most common passwords with at least 10 characters, lower case and most
// common first. Shorter ones are rejected anyway.
//
// Source: SecLists by Daniel Miessler (MIT license),
// Passwords/Common-Credentials/xato-net-10-million-passwords-1000000.txt,
// https://github.com/danielmiessler/SecLists
//
//go:embed common_passwords.txt
var commonPasswords string

var commonPasswordSet = sync.OnceValue(func() map[string]struct{} {
	set := map[string]struct{}{}
	for p := range strings.Lines(commonPasswords) {
		set[strings.TrimSpace(p)] = struct{}{}
	}
	return set
})

// PolicyError says why a password is not acceptable. Its value is a stable error code.
type PolicyError string

func (e PolicyError) Error() string { return string(e) }

// Violations of the password policy.
const (
	ErrPasswordTooShort    PolicyError = "password_too_short"
	ErrPasswordTooLong     PolicyError = "password_too_long"
	ErrPasswordTooCommon   PolicyError = "password_too_common"
	ErrPasswordTooPersonal PolicyError = "password_too_personal" // contains the name or the e-mail address
)

// CheckPassword returns a PolicyError if the password must not be used for an account with
// this e-mail address and display name.
func CheckPassword(password, email, displayName string) error {
	n := utf8.RuneCountInString(password)
	lower := strings.ToLower(password)
	switch {
	case n < minPasswordLen:
		return ErrPasswordTooShort
	case n > maxPasswordLen:
		return ErrPasswordTooLong
	}
	if _, common := commonPasswordSet()[lower]; common {
		return ErrPasswordTooCommon
	}
	local, _, _ := strings.Cut(email, "@")
	for _, personal := range []string{local, displayName} {
		personal = strings.ToLower(strings.TrimSpace(personal))
		if utf8.RuneCountInString(personal) >= minPersonalLen && strings.Contains(lower, personal) {
			return ErrPasswordTooPersonal
		}
	}
	return nil
}
