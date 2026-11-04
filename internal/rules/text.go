package rules

import (
	"fmt"
	"strings"
	"unicode"
)

var valueReplacer = strings.NewReplacer("-", "", "_", "", " ", "")

func normalizeKey(s string) string {
	var b strings.Builder
	var prev rune

	for _, r := range s {
		switch {
		case !unicode.IsLetter(r) && !unicode.IsDigit(r):
			b.WriteRune(' ')
		case unicode.IsUpper(r) && (unicode.IsLower(prev) || unicode.IsDigit(prev)):
			b.WriteRune(' ')
			b.WriteRune(unicode.ToLower(r))
		default:
			b.WriteRune(unicode.ToLower(r))
		}
		prev = r
	}
	return strings.Join(strings.Fields(b.String()), " ")
}

func normalizeValue(v any) string {
	s := strings.ToLower(strings.TrimSpace(fmt.Sprint(v)))
	return valueReplacer.Replace(s)
}
