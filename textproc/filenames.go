package textproc

import (
	"regexp"
	"strings"
	"unicode"
)

var (
	filenameToken          = regexp.MustCompile(`[\p{L}\p{M}\p{N}_.-]+`)
	numericVersion         = regexp.MustCompile(`^[vV][0-9]+(?:\.[0-9]+)+$`)
	filenameSeparatorWords = strings.NewReplacer(".", " dot ", "-", " dash ")
)

func speakFilenameSeparators(token string, speakHyphens bool) string {
	// Leave URLs with an explicit scheme and email addresses intact.
	if strings.Contains(token, "://") || strings.ContainsRune(token, '@') || !strings.ContainsRune(token, '.') {
		return token
	}
	return filenameToken.ReplaceAllStringFunc(token, func(part string) string {
		name := strings.TrimRight(part, ".")
		// Keep decimals, IP addresses and versions such as v1.2.3.
		if !strings.ContainsRune(name, '.') || strings.Contains(name, "..") ||
			strings.IndexFunc(name, unicode.IsLetter) < 0 || numericVersion.MatchString(name) {
			return part
		}
		suffix := part[len(name):]
		if speakHyphens && strings.ContainsRune(name, '-') {
			return strings.Join(strings.Fields(filenameSeparatorWords.Replace(name)), " ") + suffix
		}
		return strings.TrimPrefix(strings.ReplaceAll(name, ".", " dot "), " ") + suffix
	})
}
