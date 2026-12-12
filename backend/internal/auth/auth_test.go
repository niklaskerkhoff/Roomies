package auth

import (
	"bytes"
	"testing"
)

func TestPassword(t *testing.T) {
	hash := HashPassword("correct horse")
	if hash == HashPassword("correct horse") {
		t.Error("hashes are not salted")
	}
	tests := []struct {
		name, hash, password string
		want, wantErr        bool
	}{
		{"match", hash, "correct horse", true, false},
		{"mismatch", hash, "battery staple", false, false},
		{"garbage", "plain", "plain", false, true},
		{"other algorithm", "$argon2i$v=19$m=1,t=1,p=1$AAAA$AAAA", "x", false, true},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := VerifyPassword(tt.hash, tt.password)
			if got != tt.want || (err != nil) != tt.wantErr {
				t.Errorf("got %v, %v", got, err)
			}
		})
	}
}

func TestTokens(t *testing.T) {
	a, b := NewTokens("a"), NewTokens("b")
	token, hash := a.New()
	if other, _ := a.New(); other == token {
		t.Error("tokens repeat")
	}
	if !bytes.Equal(a.Hash(token), hash) {
		t.Error("hash is not reproducible")
	}
	if bytes.Equal(b.Hash(token), hash) {
		t.Error("hash does not depend on the secret")
	}
}
