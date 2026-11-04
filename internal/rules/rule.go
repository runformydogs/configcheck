package rules

import (
	"errors"
	"fmt"
	"regexp"
	"strings"

	"gopkg.in/yaml.v3"

	"github.com/runformydogs/configcheck/internal/finding"
	"github.com/runformydogs/configcheck/internal/walker"
)

var ErrInvalidRule = errors.New("invalid rule")

type Rule struct {
	ID             string    `yaml:"id"`
	Severity       string    `yaml:"severity"`
	Keys           StringSet `yaml:"keys"`
	Except         StringSet `yaml:"except"`
	Values         []string  `yaml:"values"`
	Regexp         bool      `yaml:"regexp"`
	AnyLiteral     bool      `yaml:"any_literal"`
	Message        string    `yaml:"message"`
	Recommendation string    `yaml:"recommendation"`

	severity finding.Severity
	badSet   map[string]struct{}
	regexps  []*regexp.Regexp
}

type StringSet map[string]struct{}

func (s *StringSet) UnmarshalYAML(node *yaml.Node) error {
	var list []string
	if err := node.Decode(&list); err != nil {
		return err
	}
	set := make(StringSet, len(list))
	for _, w := range list {
		set[normalizeKey(w)] = struct{}{}
	}
	*s = set
	return nil
}

func (s StringSet) has(w string) bool {
	_, ok := s[w]
	return ok
}

func (s StringSet) hasWordOf(text string) bool {
	for _, w := range strings.Fields(text) {
		if s.has(w) {
			return true
		}
	}
	return false
}

func (r *Rule) prepare() error {
	if r.ID == "" {
		return fmt.Errorf("%w: id is required", ErrInvalidRule)
	}

	sev, err := finding.ParseSeverity(r.Severity)
	if err != nil {
		return fmt.Errorf("%w: %w", ErrInvalidRule, err)
	}
	r.severity = sev

	if r.Message == "" || r.Recommendation == "" {
		return fmt.Errorf("%w: message and recommendation are required", ErrInvalidRule)
	}
	if !r.AnyLiteral && len(r.Values) == 0 {
		return fmt.Errorf("%w: values are required unless any_literal is true", ErrInvalidRule)
	}

	if r.Regexp {
		for _, p := range r.Values {
			re, err := regexp.Compile(p)
			if err != nil {
				return fmt.Errorf("%w: regexp %q: %w", ErrInvalidRule, p, err)
			}
			r.regexps = append(r.regexps, re)
		}
		return nil
	}

	r.badSet = make(map[string]struct{}, len(r.Values))
	for _, v := range r.Values {
		r.badSet[normalizeValue(v)] = struct{}{}
	}
	return nil
}

func (r *Rule) Check(n walker.Node) (finding.Finding, bool) {
	if len(n.KeyNames) == 0 {
		return finding.Finding{}, false
	}

	last := normalizeKey(n.KeyNames[len(n.KeyNames)-1])
	pair := last
	if len(n.KeyNames) > 1 {
		pair = normalizeKey(n.KeyNames[len(n.KeyNames)-2]) + " " + last
	}

	if !r.matchKey(last, pair) || r.Except.hasWordOf(last) {
		return finding.Finding{}, false
	}
	if !r.badValue(n.Value) {
		return finding.Finding{}, false
	}

	msg := r.Message
	if !r.AnyLiteral { // значение секрета в отчёт не попадает
		msg = strings.ReplaceAll(msg, "{value}", fmt.Sprint(n.Value))
	}
	return finding.Finding{
		RuleID:         r.ID,
		KeyPath:        n.Path,
		Severity:       r.severity,
		Message:        msg,
		Recommendation: r.Recommendation,
	}, true
}

func (r *Rule) matchKey(last, pair string) bool {
	if len(r.Keys) == 0 {
		return true
	}
	return r.Keys.has(pair) || r.Keys.has(last) || r.Keys.hasWordOf(last)
}

func (r *Rule) badValue(v any) bool {
	switch {
	case r.AnyLiteral:
		return isLiteralSecret(v)
	case r.Regexp:
		s := fmt.Sprint(v)
		for _, re := range r.regexps {
			if re.MatchString(s) {
				return true
			}
		}
		return false
	default:
		_, bad := r.badSet[normalizeValue(v)]
		return bad
	}
}

func isLiteralSecret(v any) bool {
	switch v.(type) {
	case string, int, int64, uint64, float64:
	default:
		return false
	}
	s := strings.TrimSpace(fmt.Sprint(v))
	return s != "" && !isPlaceholder(s)
}

func isPlaceholder(s string) bool {
	return strings.HasPrefix(s, "$") ||
		strings.HasPrefix(s, "vault:") ||
		(strings.HasPrefix(s, "{{") && strings.HasSuffix(s, "}}"))
}
