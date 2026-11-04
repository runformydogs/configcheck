package app

import (
	"context"
	"log/slog"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/runformydogs/configcheck/internal/api"
	"github.com/runformydogs/configcheck/internal/config"
	"github.com/runformydogs/configcheck/internal/rules"
)

func RunServers(logger *slog.Logger, cfg *config.Config, rs []rules.Rule) {
	deps := api.Deps{Rules: rs, Logger: logger}
	var servers []api.Server

	if cfg.HTTP.Enabled {
		servers = append(servers, api.NewHTTP(deps, cfg.HTTP.Addr))
	}
	if cfg.GRPC.Enabled {
		grpcSrv, err := api.NewGRPC(deps, cfg.GRPC.Addr)
		if err != nil {
			logger.Error("failed to init grpc", "err", err)
			os.Exit(2)
		}
		servers = append(servers, grpcSrv)
	}

	if len(servers) == 0 {
		logger.Warn("no servers enabled in config")
		return
	}

	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	for _, srv := range servers {
		s := srv
		go func() {
			if err := s.Start(); err != nil {
				logger.Error("server error", "name", s.Name(), "err", err)
			}
		}()
	}

	<-ctx.Done()
	logger.Info("shutting down...")

	shutdownCtx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	for _, srv := range servers {
		if err := srv.Stop(shutdownCtx); err != nil {
			logger.Error("failed to stop server", "name", srv.Name(), "err", err)
		}
	}
}
