package rules

import (
	"testing"

	"github.com/runformydogs/configcheck/internal/finding"
	"github.com/runformydogs/configcheck/internal/walker"
)

func TestLoad(t *testing.T) {
	rs, err := Load()
	if err != nil {
		t.Fatalf("Load() error = %v", err)
	}
	if len(rs) == 0 {
		t.Fatal("no rules loaded")
	}
}

func findRule(t *testing.T, rs []Rule, id string) *Rule {
	t.Helper()
	for i := range rs {
		if rs[i].ID == id {
			return &rs[i]
		}
	}
	t.Fatalf("rule %q not found", id)
	return nil
}

func TestDebugLogging(t *testing.T) {
	rs, err := Load()
	if err != nil {
		t.Fatal(err)
	}
	rule := findRule(t, rs, "debug-logging")

	node := walker.Node{
		Path:     "log.level",
		KeyNames: []string{"log", "level"},
		Value:    "debug",
	}

	f, ok := rule.Check(node)
	if !ok {
		t.Fatal("expected finding, got none")
	}
	if f.Severity != finding.Low {
		t.Errorf("severity = %v, want LOW", f.Severity)
	}
	if f.KeyPath != "log.level" {
		t.Errorf("keyPath = %q, want log.level", f.KeyPath)
	}
}

func TestPlaintextPassword(t *testing.T) {
	rs, err := Load()
	if err != nil {
		t.Fatal(err)
	}
	rule := findRule(t, rs, "plaintext-password")

	t.Run("real secret matched", func(t *testing.T) {
		node := walker.Node{
			KeyNames: []string{"database", "password"},
			Value:    "super_secret",
		}
		_, ok := rule.Check(node)
		if !ok {
			t.Error("expected finding for real password")
		}
	})

	t.Run("placeholder skipped", func(t *testing.T) {
		node := walker.Node{
			KeyNames: []string{"database", "password"},
			Value:    "${DB_PASSWORD}",
		}
		_, ok := rule.Check(node)
		if ok {
			t.Error("placeholder should not match")
		}
	})

	t.Run("except word skipped", func(t *testing.T) {
		node := walker.Node{
			KeyNames: []string{"password_file"},
			Value:    "/etc/secret",
		}
		_, ok := rule.Check(node)
		if ok {
			t.Error("password_file should not match (except)")
		}
	})
}
