package api

import (
	"context"
	"log/slog"

	"github.com/runformydogs/configcheck/internal/rules"
)

type Server interface {
	Start() error
	Stop(ctx context.Context) error
	Name() string
}

type Deps struct {
	Rules  []rules.Rule
	Logger *slog.Logger
}
