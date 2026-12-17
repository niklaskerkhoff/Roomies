package config

import (
	"os"
	"path/filepath"
	"testing"
)

func env(m map[string]string) func(string) string {
	return func(k string) string { return m[k] }
}

const goodSecret = "0123456789abcdef0123456789abcdef"

func TestSecretFiles(t *testing.T) {
	dir := t.TempDir()
	file := func(name, content string) string {
		path := filepath.Join(dir, name)
		if err := os.WriteFile(path, []byte(content), 0o600); err != nil {
			t.Fatal(err)
		}
		return path
	}
	vars := map[string]string{
		"DATABASE_URL_FILE":      file("db", "postgres://x\n"),
		"SESSION_SECRET_FILE":    file("session", goodSecret+"\n"),
		"VAPID_PUBLIC_KEY":       "public",
		"VAPID_PRIVATE_KEY_FILE": file("vapid", "private"),
	}
	c, err := load(env(vars))
	if err != nil {
		t.Fatal(err)
	}
	if c.DatabaseURL != "postgres://x" || c.SessionSecret != goodSecret || c.VAPIDPrivateKey != "private" {
		t.Errorf("config = %+v", c)
	}
	vars["SESSION_SECRET"] = goodSecret
	if _, err := load(env(vars)); err == nil {
		t.Error("expected an error for two sources of a secret")
	}
	delete(vars, "SESSION_SECRET")
	vars["SESSION_SECRET_FILE"] = filepath.Join(dir, "missing")
	if _, err := load(env(vars)); err == nil {
		t.Error("expected an error for a missing file")
	}
}

func TestLoad(t *testing.T) {
	valid := map[string]string{"DATABASE_URL": "postgres://x", "SESSION_SECRET": goodSecret}
	with := func(kv ...string) map[string]string {
		m := map[string]string{}
		for k, v := range valid {
			m[k] = v
		}
		for i := 0; i < len(kv); i += 2 {
			m[kv[i]] = kv[i+1]
		}
		return m
	}
	tests := []struct {
		name    string
		env     map[string]string
		wantErr bool
		secure  bool
	}{
		{"defaults", valid, false, false},
		{"https means secure cookies", with("APP_BASE_URL", "https://wg.example.com"), false, true},
		{"missing database", with("DATABASE_URL", ""), true, false},
		{"missing secret", with("SESSION_SECRET", ""), true, false},
		{"example secret", with("SESSION_SECRET", "change-me"), true, false},
		{"short secret", with("SESSION_SECRET", goodSecret[1:]), true, false},
		{"short secret in development", with("SESSION_SECRET", "change-me", "APP_ENV", "development"), false, false},
		{"relative base url", with("APP_BASE_URL", "wg.example.com"), true, false},
		{"invite mode", with("REGISTRATION_MODE", "invite"), false, false},
		{"unknown registration mode", with("REGISTRATION_MODE", "closed"), true, false},
		{"reset links by the operator", with("PASSWORD_RESET_DELIVERY", "admin"), false, false},
		{"reset links by mail do not exist yet", with("PASSWORD_RESET_DELIVERY", "email"), true, false},
		{"trusted proxies", with("TRUSTED_PROXIES", "172.16.0.0/12, 10.0.0.1,fd00::/8"), false, false},
		{"broken trusted proxies", with("TRUSTED_PROXIES", "proxy"), true, false},
		{"half a vapid pair", with("VAPID_PUBLIC_KEY", "abc"), true, false},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			c, err := load(env(tt.env))
			if (err != nil) != tt.wantErr {
				t.Fatalf("err = %v, wantErr %v", err, tt.wantErr)
			}
			if err == nil && c.SecureCookies() != tt.secure {
				t.Errorf("SecureCookies = %v, want %v", c.SecureCookies(), tt.secure)
			}
		})
	}
}
