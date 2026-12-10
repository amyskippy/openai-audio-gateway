package textproc

import (
	"regexp"
	"strings"
	"unicode"
)

var (
	numberOperand = regexp.MustCompile(`^[+\-−]?(?:[0-9]+(?:\.[0-9]+)?|\.[0-9]+)$`)
	fileComponent = regexp.MustCompile(`^[\p{L}\p{M}\p{N}_~.-]+$`)
	windowsPath   = regexp.MustCompile(`^[A-Za-z]:/`)
	urlScheme     = regexp.MustCompile(`^[A-Za-z][A-Za-z0-9+.-]*://`)
)

const openingTokenPunctuation = "([{\"'“‘<"

// Classify slashes on the original token, before filename rewriting separates
// its extension from its basename.
func speakSymbolsAndReferences(input string, options Options, rules symbolRules) string {
	if !(options.Filenames && strings.ContainsRune(input, '.') ||
		options.Symbols && (len(rules) != 0 || strings.ContainsRune(input, '/'))) {
		if options.Symbols {
			return speakSymbols(input, nil, "")
		}
		return input
	}
	var output strings.Builder
	var previous string
	scanned, written := 0, 0
	for token := range strings.FieldsSeq(input) {
		from := scanned + strings.Index(input[scanned:], token)
		to := from + len(token)
		spoken := token
		word := ""
		if options.Symbols && strings.ContainsRune(token, '/') {
			word = slashReading(token, previous, input[scanned:from], input[to:], options.SpeakAmbiguousSlashes)
		}
		if options.Filenames {
			spoken = speakFilenameSeparators(spoken, options.SpeakFilenameHyphens)
		}
		if word != "" {
			if options.OmitURLScheme {
				spoken = stripURLScheme(spoken)
			}
			if word == "slash" {
				if custom := options.SymbolReplacements["/"]; custom != "" {
					word = custom
				}
			}
		}
		if options.Symbols {
			tokenRules := rules
			if strings.Contains(token, "://") {
				tokenRules = nil // Keep the contents of explicit URLs intact.
			}
			spoken = speakSymbols(spoken, tokenRules, word)
		}
		if spoken != token {
			output.WriteString(input[written:from])
			output.WriteString(spoken)
			written = to
		}
		previous, scanned = token, to
	}
	if written == 0 {
		return input
	}
	output.WriteString(input[written:])
	return output.String()
}

func stripURLScheme(token string) string {
	body := strings.TrimLeft(token, openingTokenPunctuation)
	scheme := urlScheme.FindString(body)
	if scheme == "" || windowsPath.MatchString(body) {
		return token
	}
	rest := body[len(scheme):]
	if trimTokenPunctuation(rest) == "" {
		return token
	}
	return token[:len(token)-len(body)] + rest
}

func slashReading(token, previous, before, after string, speakAmbiguous bool) string {
	bare := trimTokenPunctuation(token)
	slashes := strings.Count(bare, "/")
	if slashes == 1 && bare != "24/7" {
		left, right, _ := strings.Cut(bare, "/")
		if left == "" && !strings.ContainsAny(before, "\r\n") {
			left = trimTokenPunctuation(previous)
		}
		if right == "" {
			rest := strings.TrimLeftFunc(after, func(r rune) bool { return r == '\t' || unicode.Is(unicode.Zs, r) })
			end := strings.IndexFunc(rest, unicode.IsSpace)
			if end >= 0 {
				rest = rest[:end]
			}
			right = trimTokenPunctuation(rest)
		}
		if numberOperand.MatchString(left) && numberOperand.MatchString(right) {
			return "divided by"
		}
	}
	if slashes != 0 && isSlashPath(bare, speakAmbiguous) {
		return "slash"
	}
	return ""
}

func isSlashPath(token string, speakAmbiguous bool) bool {
	if token == "/" {
		return false
	}
	if strings.Contains(token, "://") || strings.HasPrefix(token, "/") ||
		strings.HasPrefix(token, "./") || strings.HasPrefix(token, "../") ||
		strings.HasPrefix(token, "~/") || windowsPath.MatchString(token) {
		return true
	}
	if strings.IndexFunc(token, unicode.IsLetter) < 0 {
		return false // Multi-part numeric tokens can be dates.
	}
	path, directory := strings.CutSuffix(token, "/")
	components := strings.Split(path, "/")
	for _, component := range components {
		if !fileComponent.MatchString(component) {
			return false
		}
	}
	return speakAmbiguous || directory || len(components) > 2 || strings.ContainsRune(token, '.')
}

func trimTokenPunctuation(token string) string {
	token = strings.TrimLeft(token, openingTokenPunctuation)
	return strings.TrimRight(token, ")]}\"'”’>.,;:!?")
}
