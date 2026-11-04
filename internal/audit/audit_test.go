package audit

import (
	"testing"

	"github.com/runformydogs/configcheck/internal/finding"
	"github.com/runformydogs/configcheck/internal/rules"
)

func mustLoadRules(t *testing.T) []rules.Rule {
	t.Helper()
	rs, err := rules.Load()
	if err != nil {
		t.Fatalf("load rules: %v", err)
	}
	return rs
}

func TestCheckClean(t *testing.T) {
	rs := mustLoadRules(t)
	cfg := []byte(`
log:
  level: info
server:
  host: 127.0.0.1
  tls: true
`)

	got, err := Check(cfg, rs)
	if err != nil {
		t.Fatalf("Check() error = %v", err)
	}
	if len(got) != 0 {
		t.Errorf("expected 0 findings, got %d: %+v", len(got), got)
	}
}

func TestCheckDebug(t *testing.T) {
	rs := mustLoadRules(t)
	cfg := []byte(`
log:
  level: debug
`)

	got, err := Check(cfg, rs)
	if err != nil {
		t.Fatal(err)
	}
	if len(got) != 1 {
		t.Fatalf("expected 1 finding, got %d", len(got))
	}
	if got[0].RuleID != "debug-logging" {
		t.Errorf("ruleID = %q, want debug-logging", got[0].RuleID)
	}
	if got[0].Severity != finding.Low {
		t.Errorf("severity = %v, want LOW", got[0].Severity)
	}
}

func TestCheckMultipleSorted(t *testing.T) {
	rs := mustLoadRules(t)
	cfg := []byte(`
log:
  level: debug
storage:
  digest-algorithm: MD5
`)

	got, err := Check(cfg, rs)
	if err != nil {
		t.Fatal(err)
	}
	if len(got) < 2 {
		t.Fatalf("expected at least 2 findings, got %d", len(got))
	}
	if got[0].Severity != finding.High {
		t.Errorf("first finding severity = %v, want HIGH", got[0].Severity)
	}
}

func TestCheckInvalidYAML(t *testing.T) {
	rs := mustLoadRules(t)
	_, err := Check([]byte(`{"a": }`), rs)
	if err == nil {
		t.Error("expected parse error, got nil")
	}
}
