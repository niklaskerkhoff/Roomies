//go:build dev

package main

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"time"

	"roomies/internal/config"
	"roomies/internal/seed"
	"roomies/internal/store"
)

func init() { commands["seed"] = runSeed }

// runSeed creates the demo household. The demo users have a public password, so the
// command is not part of the production binary and also refused in production.
func runSeed(ctx context.Context, _ []string) error {
	cfg, err := config.Load()
	if err != nil {
		return err
	}
	if cfg.Production() {
		return errors.New("seed is only available with APP_ENV=development")
	}
	st, err := store.Open(ctx, cfg.DatabaseURL)
	if err != nil {
		return err
	}
	defer st.Close()
	if err := st.Migrate(ctx); err != nil {
		return err
	}
	if err := seed.Run(ctx, st, time.Now()); err != nil {
		return err
	}
	fmt.Printf("Created the demo household. Log in as %s with the password %q.\n", strings.Join(seed.Emails, ", "), seed.Password)
	return nil
}
