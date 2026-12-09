package textproc

import (
	"regexp"
	"strings"
	"unicode"
)

var (
	nonSpaceToken  = regexp.MustCompile(`[^\s\p{Z}]+`)
	filenameToken  = regexp.MustCompile(`[\p{L}\p{M}\p{N}_.-]+`)
	numericVersion = regexp.MustCompile(`^[vV][0-9]+(?:\.[0-9]+)+$`)
)

func speakFilenameDots(input string) string {
	return nonSpaceToken.ReplaceAllStringFunc(input, func(token string) string {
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
			spoken := strings.TrimPrefix(strings.ReplaceAll(name, ".", " dot "), " ")
			return spoken + part[len(name):]
		})
	})
}
