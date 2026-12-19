package main

import (
	"context"
	"log/slog"
	"os"
	"os/signal"
	"syscall"

	"github.com/davidlondono/dcs-165-release-proof/internal/appmodules/generated"
	"github.com/davidlondono/dcs-165-release-proof/internal/bootstrap"
	"github.com/davidlondono/dcs-165-release-proof/internal/platform/config"
)

func main() {
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	cfg, err := config.LoadSharedFrom(os.LookupEnv)
	if err != nil {
		slog.Error("configuration invalid", "error", err)
		os.Exit(1)
	}
	cfg.PrivateUIServiceCredential, err = config.LoadPrivateUIFrom(os.LookupEnv, cfg.PublicURL)
	if err != nil {
		slog.Error("private UI configuration invalid", "error", err)
		os.Exit(1)
	}

	if err := bootstrap.Run(ctx, cfg, generated.Plan()); err != nil {
		slog.Error("application stopped", "error", err)
		os.Exit(1)
	}
}
