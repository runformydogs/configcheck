package main

import (
	"context"
	"flag"
	"fmt"
	"io"
	"log/slog"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/runformydogs/configcheck/internal/api"
	"github.com/runformydogs/configcheck/internal/audit"
	"github.com/runformydogs/configcheck/internal/config"
	"github.com/runformydogs/configcheck/internal/finding"
	"github.com/runformydogs/configcheck/internal/rules"
)

func main() {
	configPath := flag.String("config", "config.yaml", "путь к конфигу приложения")
	var silent bool
	flag.BoolVar(&silent, "s", false, "не выходить с ошибкой при наличии проблем")
	flag.BoolVar(&silent, "silent", false, "не выходить с ошибкой при наличии проблем")
	var useStdin bool
	flag.BoolVar(&useStdin, "stdin", false, "прочитать конфигурацию из стандартного потока ввода")

	flag.Parse()

	cfg, err := config.Load(*configPath)
	if err != nil {
		fmt.Fprintf(os.Stderr, "Warning: %v. Using defaults.\n", err)
		cfg = &config.Config{}
	}

	var logLevel slog.Level
	switch cfg.Log.Level {
	case "debug":
		logLevel = slog.LevelDebug
	case "warn":
		logLevel = slog.LevelWarn
	case "error":
		logLevel = slog.LevelError
	default:
		logLevel = slog.LevelInfo
	}

	var handler slog.Handler
	if cfg.Log.Format == "json" {
		handler = slog.NewJSONHandler(os.Stderr, &slog.HandlerOptions{Level: logLevel})
	} else {
		handler = slog.NewTextHandler(os.Stderr, &slog.HandlerOptions{Level: logLevel})
	}
	logger := slog.New(handler)
	slog.SetDefault(logger)

	rs, err := rules.Load()
	if err != nil {
		logger.Error("failed to load rules", "err", err)
		os.Exit(2)
	}

	if flag.Arg(0) != "" || useStdin {
		runCLI(logger, rs, useStdin, silent)
		return
	}

	runServers(logger, cfg, rs)
}

func runCLI(logger *slog.Logger, rs []rules.Rule, useStdin, silent bool) {
	data, err := readInput(useStdin, flag.Arg(0))
	if err != nil {
		logger.Error("input error", "err", err)
		os.Exit(2)
	}

	findings, err := audit.Check(data, rs)
	if err != nil {
		logger.Error("audit error", "err", err)
		os.Exit(2)
	}

	printFindings(findings)

	if len(findings) > 0 && !silent {
		os.Exit(1)
	}
}

func runServers(logger *slog.Logger, cfg *config.Config, rs []rules.Rule) {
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

func readInput(useStdin bool, path string) ([]byte, error) {
	if useStdin {
		return io.ReadAll(os.Stdin)
	}
	if path == "" {
		return nil, fmt.Errorf("config file path is required (or use --stdin)")
	}
	return os.ReadFile(path)
}

func printFindings(findings []finding.Finding) {
	if len(findings) == 0 {
		fmt.Println("Проблем не найдено.")
		return
	}

	fmt.Printf("Найдено проблем: %d\n\n", len(findings))
	for _, f := range findings {
		fmt.Printf("[%s] %s\n", f.Severity, f.KeyPath)
		fmt.Printf("  Проблема: %s\n", f.Message)
		fmt.Printf("  Рекомендация: %s\n\n", f.Recommendation)
	}
}
