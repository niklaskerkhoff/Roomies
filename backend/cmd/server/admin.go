package main

import (
	"context"
	"os"
	"time"

	"roomies/internal/adminops"
	"roomies/internal/auth"
	"roomies/internal/config"
	"roomies/internal/store"
)

// Temporary, see package adminops.
func init() { commands["admin"] = admin }

func admin(ctx context.Context, args []string) error {
	cfg, err := config.Load()
	if err != nil {
		return err
	}
	st, err := store.Open(ctx, cfg.DatabaseURL)
	if err != nil {
		return err
	}
	defer st.Close()
	return adminops.Run(ctx, adminops.Env{
		Store: st, Tokens: auth.NewTokens(cfg.SessionSecret), BaseURL: cfg.BaseURL, Now: time.Now(), Out: os.Stdout,
	}, args)
}
