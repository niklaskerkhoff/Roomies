package config

import "testing"

func env(m map[string]string) func(string) string {
	return func(k string) string { return m[k] }
}

func TestLoad(t *testing.T) {
	valid := map[string]string{"DATABASE_URL": "postgres://x", "SESSION_SECRET": "s"}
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
		{"example secret on https", with("APP_BASE_URL", "https://wg.example.com", "SESSION_SECRET", "change-me"), true, true},
		{"relative base url", with("APP_BASE_URL", "wg.example.com"), true, false},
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
