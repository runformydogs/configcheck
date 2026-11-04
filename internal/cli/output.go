package cli

import (
	"fmt"

	"github.com/runformydogs/configcheck/internal/finding"
)

func PrintFindings(findings []finding.Finding) {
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
