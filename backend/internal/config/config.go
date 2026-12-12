// Package config reads the server configuration from environment variables.
package config

import (
	"errors"
	"fmt"
	"net/netip"
	"net/url"
	"os"
	"strings"
)

// Config is the complete server configuration.
type Config struct {
	Env             string // "development" or "production"
	ListenAddr      string
	BaseURL         *url.URL
	DatabaseURL     string
	SessionSecret   string
	VAPIDPublicKey  string
	VAPIDPrivateKey string
	VAPIDSubject    string
	AssetDir        string

	RegistrationMode      string // RegistrationOpen or RegistrationInvite
	PasswordResetDelivery string // ResetByAdmin, later also ResetByEmail

	// TrustedProxies are the networks whose X-Forwarded-For header is believed.
	TrustedProxies []netip.Prefix
}

// Values of REGISTRATION_MODE and PASSWORD_RESET_DELIVERY.
const (
	RegistrationOpen   = "open"
	RegistrationInvite = "invite"
	ResetByAdmin       = "admin"
	ResetByEmail       = "email"
)

// minSecretBytes also rules out the example values of this repository.
const minSecretBytes = 32

// Production reports whether the server runs in production mode.
func (c Config) Production() bool { return c.Env == "production" }

// SecureCookies reports whether session cookies must carry the Secure flag.
func (c Config) SecureCookies() bool { return c.BaseURL.Scheme == "https" }

// Load reads and validates the configuration.
func Load() (Config, error) { return load(os.Getenv) }

func load(getenv func(string) string) (Config, error) {
	get := func(key, fallback string) string {
		if v := strings.TrimSpace(getenv(key)); v != "" {
			return v
		}
		return fallback
	}
	var errs []error
	// secret reads NAME, or the file in NAME_FILE (Docker secrets).
	secret := func(key string) string {
		value, file := get(key, ""), get(key+"_FILE", "")
		if file == "" {
			return value
		}
		if value != "" {
			errs = append(errs, fmt.Errorf("set either %s or %s_FILE", key, key))
		}
		content, err := os.ReadFile(file)
		if err != nil {
			errs = append(errs, fmt.Errorf("%s_FILE: %w", key, err))
		}
		return strings.TrimSpace(string(content))
	}
	c := Config{
		Env:             get("APP_ENV", "production"),
		ListenAddr:      get("LISTEN_ADDR", ":8080"),
		DatabaseURL:     secret("DATABASE_URL"),
		SessionSecret:   secret("SESSION_SECRET"),
		VAPIDPublicKey:  get("VAPID_PUBLIC_KEY", ""),
		VAPIDPrivateKey: secret("VAPID_PRIVATE_KEY"),
		VAPIDSubject:    get("VAPID_SUBJECT", ""),
		AssetDir:        get("ASSET_DIR", ""),

		RegistrationMode:      get("REGISTRATION_MODE", RegistrationOpen),
		PasswordResetDelivery: get("PASSWORD_RESET_DELIVERY", ResetByAdmin),
	}

	if c.DatabaseURL == "" {
		errs = append(errs, errors.New("DATABASE_URL is required"))
	}
	switch {
	case c.SessionSecret == "":
		errs = append(errs, errors.New("SESSION_SECRET is required"))
	case c.Production() && len(c.SessionSecret) < minSecretBytes:
		errs = append(errs, fmt.Errorf("SESSION_SECRET must be random and have at least %d characters, generate it with: openssl rand -hex 32", minSecretBytes))
	}
	base, err := url.Parse(get("APP_BASE_URL", "http://localhost:8080"))
	if err != nil || base.Host == "" || (base.Scheme != "http" && base.Scheme != "https") {
		errs = append(errs, fmt.Errorf("APP_BASE_URL must be an absolute http(s) URL"))
	}
	c.BaseURL = base
	if c.RegistrationMode != RegistrationOpen && c.RegistrationMode != RegistrationInvite {
		errs = append(errs, fmt.Errorf("REGISTRATION_MODE must be %s or %s", RegistrationOpen, RegistrationInvite))
	}
	switch c.PasswordResetDelivery {
	case ResetByAdmin:
	case ResetByEmail:
		// Better no start than users waiting for a mail that never comes.
		errs = append(errs, errors.New("PASSWORD_RESET_DELIVERY=email is not implemented yet"))
	default:
		errs = append(errs, fmt.Errorf("PASSWORD_RESET_DELIVERY must be %s", ResetByAdmin))
	}
	if c.TrustedProxies, err = parsePrefixes(get("TRUSTED_PROXIES", "")); err != nil {
		errs = append(errs, fmt.Errorf("TRUSTED_PROXIES: %w", err))
	}
	if (c.VAPIDPublicKey == "") != (c.VAPIDPrivateKey == "") {
		errs = append(errs, errors.New("VAPID_PUBLIC_KEY and VAPID_PRIVATE_KEY must be set together"))
	}
	return c, errors.Join(errs...)
}

// parsePrefixes parses a comma-separated list of networks or single addresses.
func parsePrefixes(list string) ([]netip.Prefix, error) {
	var prefixes []netip.Prefix
	for v := range strings.SplitSeq(list, ",") {
		v = strings.TrimSpace(v)
		if v == "" {
			continue
		}
		if ip, err := netip.ParseAddr(v); err == nil {
			prefixes = append(prefixes, netip.PrefixFrom(ip, ip.BitLen()))
			continue
		}
		p, err := netip.ParsePrefix(v)
		if err != nil {
			return nil, err
		}
		prefixes = append(prefixes, p)
	}
	return prefixes, nil
}
