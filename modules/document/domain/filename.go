package domain

import (
	"strings"
	"unicode"
)

const maxFileNameRunes = 80

// SafeFileName turns free text into a file name without the extension. Letters and digits are kept,
// spaces and hyphens become single hyphens, and every other character (path separators, quotes, control
// characters) is dropped. An empty result gives the fallback.
func SafeFileName(raw, fallback string) string {
	var b strings.Builder
	lastHyphen := true
	for _, r := range raw {
		switch {
		case unicode.IsLetter(r) || unicode.IsDigit(r):
			b.WriteRune(r)
			lastHyphen = false
		case (unicode.IsSpace(r) || r == '-' || r == '_') && !lastHyphen:
			b.WriteRune('-')
			lastHyphen = true
		}
	}
	name := []rune(strings.TrimRight(b.String(), "-"))
	if len(name) > maxFileNameRunes {
		name = []rune(strings.TrimRight(string(name[:maxFileNameRunes]), "-"))
	}
	if len(name) == 0 {
		return fallback
	}
	return string(name)
}
