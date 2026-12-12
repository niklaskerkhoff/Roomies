// Command server runs the Roomies API and serves the PWA.
//
// Subcommands: serve (default), healthcheck, gen-vapid and admin; development builds also
// have seed.
package main

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"net"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"
	_ "time/tzdata" // the runtime image has no zoneinfo

	"roomies/internal/account"
	"roomies/internal/config"
	httpapi "roomies/internal/http"
	"roomies/internal/maintenance"
	"roomies/internal/notify"
	"roomies/internal/realtime"
	"roomies/internal/store"
)

// commands are the subcommands of the binary. Other files of this package add theirs.
var commands = map[string]func(ctx context.Context, args []string) error{
	"serve":       serve,
	"healthcheck": healthcheck,
	"gen-vapid":   genVAPID,
}

func main() {
	name, args := "serve", []string(nil)
	if len(os.Args) > 1 {
		name, args = os.Args[1], os.Args[2:]
	}
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	err := fmt.Errorf("unknown command %q", name)
	if run, ok := commands[name]; ok {
		err = run(ctx, args)
	}
	if err != nil {
		fmt.Fprintln(os.Stderr, "error:", err)
		os.Exit(1)
	}
}

func serve(ctx context.Context, _ []string) error {
	cfg, err := config.Load()
	if err != nil {
		return err
	}
	if cfg.Production() {
		slog.SetDefault(slog.New(slog.NewJSONHandler(os.Stdout, nil)))
	}

	st, err := store.Open(ctx, cfg.DatabaseURL)
	if err != nil {
		return err
	}
	defer st.Close()
	if err := st.Migrate(ctx); err != nil {
		return err
	}

	var notifier notify.Notifier = notify.Disabled{}
	if cfg.VAPIDPublicKey != "" {
		notifier = notify.NewWebPush(st, notify.VAPID{PublicKey: cfg.VAPIDPublicKey, PrivateKey: cfg.VAPIDPrivateKey, Subject: cfg.VAPIDSubject})
	} else {
		slog.Warn("push notifications are disabled, VAPID keys are missing")
	}
	notifications := notify.NewService(st, notifier)
	defer notifications.Wait()
	if cfg.VAPIDPublicKey != "" {
		go notifications.Run(ctx)
	}

	var reset account.ResetDelivery
	if cfg.PasswordResetDelivery == config.ResetByEmail {
		reset = account.EmailDelivery{}
	}

	go maintenance.Run(ctx, st, httpapi.SessionIdleTimeout)

	hub := &realtime.Hub{}
	srv := &http.Server{
		Addr:              cfg.ListenAddr,
		Handler:           httpapi.New(httpapi.Deps{Config: cfg, Store: st, Hub: hub, Notify: notifications, Reset: reset}).Handler(),
		ReadHeaderTimeout: 10 * time.Second,
		IdleTimeout:       2 * time.Minute,
	}
	srv.RegisterOnShutdown(hub.Shutdown) // hijacked connections are not closed otherwise
	errc := make(chan error, 1)
	go func() { errc <- srv.ListenAndServe() }()
	slog.Info("listening", "addr", cfg.ListenAddr, "baseUrl", cfg.BaseURL.String())

	select {
	case err := <-errc:
		return err
	case <-ctx.Done():
	}
	slog.Info("shutting down")
	shutdownCtx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	if err := srv.Shutdown(shutdownCtx); err != nil && !errors.Is(err, context.DeadlineExceeded) {
		return err
	}
	return nil
}

// genVAPID prints a new key pair in .env format.
func genVAPID(context.Context, []string) error {
	public, private, err := notify.GenerateVAPIDKeys()
	if err != nil {
		return err
	}
	fmt.Printf("VAPID_PUBLIC_KEY=%s\nVAPID_PRIVATE_KEY=%s\n", public, private)
	return nil
}

// healthcheck is used by the container HEALTHCHECK because the image has no shell.
func healthcheck(ctx context.Context, _ []string) error {
	addr := os.Getenv("LISTEN_ADDR")
	if addr == "" {
		addr = ":8080"
	}
	_, port, err := net.SplitHostPort(addr)
	if err != nil {
		return err
	}
	ctx, cancel := context.WithTimeout(ctx, 2*time.Second)
	defer cancel()
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, "http://127.0.0.1:"+port+"/healthz", nil)
	if err != nil {
		return err
	}
	res, err := http.DefaultClient.Do(req)
	if err != nil {
		return err
	}
	defer func() { _ = res.Body.Close() }()
	if res.StatusCode != http.StatusOK {
		return fmt.Errorf("unhealthy: %s", res.Status)
	}
	return nil
}
