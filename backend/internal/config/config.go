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
	c := Config{
		Env:             get("APP_ENV", "production"),
		ListenAddr:      get("LISTEN_ADDR", ":8080"),
		DatabaseURL:     get("DATABASE_URL", ""),
		SessionSecret:   get("SESSION_SECRET", ""),
		VAPIDPublicKey:  get("VAPID_PUBLIC_KEY", ""),
		VAPIDPrivateKey: get("VAPID_PRIVATE_KEY", ""),
		VAPIDSubject:    get("VAPID_SUBJECT", ""),
		AssetDir:        get("ASSET_DIR", ""),

		RegistrationMode:      get("REGISTRATION_MODE", RegistrationOpen),
		PasswordResetDelivery: get("PASSWORD_RESET_DELIVERY", ResetByAdmin),
	}

	var errs []error
	if c.DatabaseURL == "" {
		errs = append(errs, errors.New("DATABASE_URL is required"))
	}
	if c.SessionSecret == "" {
		errs = append(errs, errors.New("SESSION_SECRET is required"))
	}
	base, err := url.Parse(get("APP_BASE_URL", "http://localhost:8080"))
	if err != nil || base.Host == "" || (base.Scheme != "http" && base.Scheme != "https") {
		errs = append(errs, fmt.Errorf("APP_BASE_URL must be an absolute http(s) URL"))
	}
	c.BaseURL = base
	// The example value is public, so it must never protect a real deployment.
	if c.Production() && base != nil && base.Scheme == "https" && c.SessionSecret == "change-me" {
		errs = append(errs, errors.New("SESSION_SECRET still has the example value"))
	}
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
