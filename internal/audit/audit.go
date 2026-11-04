package audit

import (
	"cmp"
	"slices"

	"github.com/runformydogs/configcheck/internal/finding"
	"github.com/runformydogs/configcheck/internal/parser"
	"github.com/runformydogs/configcheck/internal/rules"
	"github.com/runformydogs/configcheck/internal/walker"
)

func Check(data []byte, rs []rules.Rule) ([]finding.Finding, error) {
	cfg, err := parser.Parse(data)
	if err != nil {
		return nil, err
	}

	var found []finding.Finding
	walker.Walk(cfg, func(n walker.Node) {
		for i := range rs {
			if f, ok := rs[i].Check(n); ok {
				found = append(found, f)
			}
		}
	})

	slices.SortFunc(found, func(a, b finding.Finding) int {
		return cmp.Or(
			cmp.Compare(b.Severity, a.Severity),
			cmp.Compare(a.KeyPath, b.KeyPath),
			cmp.Compare(a.RuleID, b.RuleID),
		)
	})
	return found, nil
}
