package main

import (
	"flag"
	"fmt"
	"io"
	"os"

	"github.com/runformydogs/configcheck/internal/audit"
	"github.com/runformydogs/configcheck/internal/finding"
	"github.com/runformydogs/configcheck/internal/rules"
)

func main() {
	var silent bool
	flag.BoolVar(&silent, "s", false, "не выходить с ошибкой при наличии проблем")
	flag.BoolVar(&silent, "silent", false, "не выходить с ошибкой при наличии проблем")

	var useStdin bool
	flag.BoolVar(&useStdin, "stdin", false, "прочитать конфигурацию из стандартного потока ввода")

	flag.Parse()

	data, err := readInput(useStdin, flag.Arg(0))
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error: %v\n", err)
		os.Exit(2)
	}

	rs, err := rules.Load()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error loading rules: %v\n", err)
		os.Exit(2)
	}

	findings, err := audit.Check(data, rs)
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error parsing config: %v\n", err)
		os.Exit(2)
	}

	printFindings(findings)

	if len(findings) > 0 && !silent {
		os.Exit(1)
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
