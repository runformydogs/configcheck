package finding

import (
	"errors"
	"fmt"
	"strings"
)

var ErrInvalidSeverity = errors.New("invalid severity")

type Severity int

const (
	Low Severity = iota + 1
	Medium
	High
)

func (s Severity) String() string {
	switch s {
	case Low:
		return "LOW"
	case Medium:
		return "MEDIUM"
	case High:
		return "HIGH"
	}
	return "UNKNOWN"
}

func ParseSeverity(s string) (Severity, error) {
	switch strings.ToLower(strings.TrimSpace(s)) {
	case "low":
		return Low, nil
	case "medium":
		return Medium, nil
	case "high":
		return High, nil
	}
	return 0, fmt.Errorf("%w: %q", ErrInvalidSeverity, s)
}

type Finding struct {
	RuleID         string
	KeyPath        string
	Severity       Severity
	Message        string
	Recommendation string
}
