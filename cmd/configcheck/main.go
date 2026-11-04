package main

import (
	"flag"
	"fmt"
	"log/slog"
	"os"

	"github.com/runformydogs/configcheck/internal/app"
	"github.com/runformydogs/configcheck/internal/cli"
	"github.com/runformydogs/configcheck/internal/config"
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

	logger := setupLogger(cfg)

	rs, err := rules.Load()
	if err != nil {
		logger.Error("failed to load rules", "err", err)
		os.Exit(2)
	}

	if flag.Arg(0) != "" || useStdin {
		cli.Run(logger, rs, useStdin, silent)
		return
	}

	app.RunServers(logger, cfg, rs)
}

func setupLogger(cfg *config.Config) *slog.Logger {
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
	return logger
}
