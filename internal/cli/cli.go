package cli

import (
	"cmp"
	"fmt"
	"io"
	"io/fs"
	"log/slog"
	"os"
	"path/filepath"
	"runtime"
	"slices"
	"strings"

	"github.com/runformydogs/configcheck/internal/audit"
	"github.com/runformydogs/configcheck/internal/finding"
	"github.com/runformydogs/configcheck/internal/rules"
)

func Run(logger *slog.Logger, rs []rules.Rule, useStdin, silent bool) {
	if useStdin {
		data, err := io.ReadAll(os.Stdin)
		if err != nil {
			logger.Error("input error", "err", err)
			os.Exit(2)
		}
		runAudit(logger, rs, data, "<stdin>", silent)
		return
	}

	path := os.Args[1]
	info, err := os.Stat(path)
	if err != nil {
		logger.Error("failed to stat path", "path", path, "err", err)
		os.Exit(2)
	}

	if info.IsDir() {
		scanDirectory(logger, rs, path, silent)
	} else {
		scanSingleFile(logger, rs, path, info, silent)
	}
}

func scanSingleFile(logger *slog.Logger, rs []rules.Rule, path string, info fs.FileInfo, silent bool) {
	data, err := os.ReadFile(path)
	if err != nil {
		logger.Error("failed to read file", "err", err)
		os.Exit(2)
	}

	findings, err := audit.Check(data, rs)
	if err != nil {
		logger.Error("audit error", "file", path, "err", err)
		os.Exit(2)
	}

	if permFinding := checkPermissions(path, info); permFinding != nil {
		findings = append(findings, *permFinding)
		slices.SortFunc(findings, func(a, b finding.Finding) int {
			return cmp.Or(
				cmp.Compare(b.Severity, a.Severity),
				cmp.Compare(a.KeyPath, b.KeyPath),
				cmp.Compare(a.RuleID, b.RuleID),
			)
		})
	}

	PrintFindings(findings)
	if len(findings) > 0 && !silent {
		os.Exit(1)
	}
}

func scanDirectory(logger *slog.Logger, rs []rules.Rule, path string, silent bool) {
	logger.Info("scanning directory", "path", path)
	totalFindings := 0

	err := filepath.WalkDir(path, func(p string, d fs.DirEntry, err error) error {
		if err != nil {
			logger.Warn("error accessing path", "path", p, "err", err)
			return nil
		}
		if d.IsDir() {
			return nil
		}

		ext := strings.ToLower(filepath.Ext(p))
		if ext != ".yaml" && ext != ".yml" && ext != ".json" {
			return nil
		}

		fileInfo, _ := d.Info()
		data, err := os.ReadFile(p)
		if err != nil {
			logger.Error("failed to read file", "file", p, "err", err)
			return nil
		}

		findings, err := audit.Check(data, rs)
		if err != nil {
			logger.Error("failed to parse config", "file", p, "err", err)
			return nil
		}

		if permFinding := checkPermissions(p, fileInfo); permFinding != nil {
			findings = append(findings, *permFinding)
			slices.SortFunc(findings, func(a, b finding.Finding) int {
				return cmp.Or(
					cmp.Compare(b.Severity, a.Severity),
					cmp.Compare(a.KeyPath, b.KeyPath),
					cmp.Compare(a.RuleID, b.RuleID),
				)
			})
		}

		fmt.Printf("\n=== Файл: %s ===\n", p)
		PrintFindings(findings)
		totalFindings += len(findings)
		return nil
	})

	if err != nil {
		logger.Error("failed to walk directory", "err", err)
		os.Exit(2)
	}

	if totalFindings > 0 && !silent {
		os.Exit(1)
	}
}

func runAudit(logger *slog.Logger, rs []rules.Rule, data []byte, name string, silent bool) {
	findings, err := audit.Check(data, rs)
	if err != nil {
		logger.Error("audit error", "file", name, "err", err)
		os.Exit(2)
	}
	PrintFindings(findings)
	if len(findings) > 0 && !silent {
		os.Exit(1)
	}
}

func checkPermissions(path string, info fs.FileInfo) *finding.Finding {
	if runtime.GOOS == "windows" {
		return nil // Пропускаем для Windows
	}

	perm := info.Mode().Perm()
	if perm&0077 != 0 {
		return &finding.Finding{
			RuleID:         "file-permissions",
			KeyPath:        path,
			Severity:       finding.Medium,
			Message:        fmt.Sprintf("файл имеет слишком широкие права доступа (%04o)", perm),
			Recommendation: "Измените права доступа к файлу (например, chmod 600 или 640).",
		}
	}
	return nil
}
