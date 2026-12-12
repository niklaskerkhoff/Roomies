package auth

import (
	"crypto/hmac"
	"crypto/rand"
	"crypto/sha256"
	"encoding/base64"
)

// Tokens creates and hashes opaque random tokens (sessions, invites). Only keyed
// hashes are stored, so a leaked database does not contain usable tokens.
type Tokens struct{ secret []byte }

// NewTokens returns a Tokens using the given hash key.
func NewTokens(secret string) Tokens { return Tokens{secret: []byte(secret)} }

// New returns a random token and its hash.
func (t Tokens) New() (token string, hash []byte) {
	raw := make([]byte, 32)
	_, _ = rand.Read(raw) // never fails, see crypto/rand
	token = base64.RawURLEncoding.EncodeToString(raw)
	return token, t.Hash(token)
}

// Hash returns the stored form of a token.
func (t Tokens) Hash(token string) []byte {
	mac := hmac.New(sha256.New, t.secret)
	mac.Write([]byte(token))
	return mac.Sum(nil)
}
