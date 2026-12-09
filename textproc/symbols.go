package textproc

import (
	"sort"
	"strings"
	"unicode"
	"unicode/utf8"
)

var spokenSymbols = map[rune]string{
	'−': "minus",
	'±': "plus or minus",
	'×': "times",
	'÷': "divided by",
	'≠': "does not equal",
	'≈': "approximately equals",
	'≤': "less than or equal to",
	'≥': "greater than or equal to",
	'←': "left arrow",
	'→': "right arrow",
	'↔': "left right arrow",
	'⇒': "implies",
	'⇔': "if and only if",
	'©': "copyright",
	'®': "registered trademark",
	'™': "trademark",
}

var inlineCodeSymbolRules = newSymbolRules(map[string]string{
	"!":  "exclamation mark",
	"\"": "double quote",
	"#":  "hash",
	"$":  "dollar sign",
	"%":  "percent sign",
	"&":  "ampersand",
	"'":  "single quote",
	"(":  "left parenthesis",
	")":  "right parenthesis",
	"*":  "asterisk",
	"+":  "plus",
	",":  "comma",
	"-":  "dash",
	".":  "dot",
	":":  "colon",
	";":  "semicolon",
	"<":  "less than",
	"=":  "equals",
	">":  "greater than",
	"?":  "question mark",
	"@":  "at sign",
	"[":  "left bracket",
	"\\": "backslash",
	"]":  "right bracket",
	"^":  "caret",
	"_":  "underscore",
	"`":  "backtick",
	"{":  "left brace",
	"|":  "pipe",
	"}":  "right brace",
	"~":  "tilde",
}, false)

type symbolRules map[byte][]symbolRule

type symbolRule struct {
	key, reading         string
	startsWord, endsWord bool
	containsSlash        bool
}

func newSymbolRules(replacements map[string]string, wholeWords bool) symbolRules {
	if len(replacements) == 0 {
		return nil
	}
	rules := make(symbolRules)
	for key, reading := range replacements {
		if key == "" || reading == "" || key == "/" {
			continue // Slash uses the context determined by slashReading.
		}
		first, _ := utf8.DecodeRuneInString(key)
		last, _ := utf8.DecodeLastRuneInString(key)
		rules[key[0]] = append(rules[key[0]], symbolRule{
			key: key, reading: reading, startsWord: wholeWords && wordCharacter(first), endsWord: wholeWords && wordCharacter(last),
			containsSlash: strings.ContainsRune(key, '/'),
		})
	}
	for _, group := range rules {
		sort.Slice(group, func(i, j int) bool { return len(group[i].key) > len(group[j].key) })
	}
	return rules
}

func (rules symbolRules) match(input string, offset int, r rune, slash string) (string, int) {
	if r == '/' && slash != "" {
		return slash, 1
	}
	for _, rule := range rules[input[offset]] {
		if (slash != "" && rule.containsSlash) || !strings.HasPrefix(input[offset:], rule.key) {
			continue
		}
		previous, _ := utf8.DecodeLastRuneInString(input[:offset])
		end := offset + len(rule.key)
		next, _ := utf8.DecodeRuneInString(input[end:])
		if (rule.startsWord && wordCharacter(previous)) || (rule.endsWord && wordCharacter(next)) {
			continue
		}
		return rule.reading, len(rule.key)
	}
	if spoken, ok := spokenSymbols[r]; ok {
		return spoken, utf8.RuneLen(r)
	}
	return "", 0
}

func speakSymbols(input string, rules symbolRules, slash string) string {
	return renderSpokenSymbols(input, rules, slash, false)
}

func speakInlineCode(input string) string {
	return renderSpokenSymbols(input, inlineCodeSymbolRules, "slash", true)
}

type spokenSymbol struct {
	start, end int
	reading    string
}

func nextSpokenSymbol(input string, offset int, rules symbolRules, slash string) (spokenSymbol, bool) {
	for index, r := range input[offset:] {
		i := offset + index
		spoken, size := rules.match(input, i, r, slash)
		if size == 0 {
			continue
		}
		end := i + size
		switch selector, size := utf8.DecodeRuneInString(input[end:]); selector {
		case '\uFE0F':
			continue // Leave explicit emoji presentation to the emoji stage.
		case '\uFE0E':
			end += size
		}
		return spokenSymbol{i, end, spoken}, true
	}
	return spokenSymbol{}, false
}

func renderSpokenSymbols(input string, rules symbolRules, slash string, pauseInlineCode bool) string {
	symbol, found := nextSpokenSymbol(input, 0, rules, slash)
	if !found {
		return input
	}
	var output strings.Builder
	start := 0
	previousGapWasShort := false
	for found {
		next, hasNext := nextSpokenSymbol(input, symbol.end, rules, slash)
		reading := symbol.reading
		literal := input[start:symbol.start]
		if pauseInlineCode {
			shortGap := false
			if hasNext {
				gap := strings.TrimSpace(input[symbol.end:next.start])
				if gap == "" {
					reading += ","
				}
				shortGap = isShortCodeWord(gap)
			}
			if previousGapWasShort || shortGap {
				literal = strings.TrimRightFunc(literal, unicode.IsSpace)
				if literal != "" {
					literal += ","
				}
			}
			previousGapWasShort = shortGap
		}
		output.WriteString(literal)
		start = symbol.end
		writeSpokenSymbol(&output, reading, input[start:])
		symbol, found = next, hasNext
	}
	output.WriteString(input[start:])
	return output.String()
}

func isShortCodeWord(gap string) bool {
	return gap != "" && utf8.RuneCountInString(gap) < 4 && !strings.ContainsFunc(gap, func(r rune) bool {
		return !wordCharacter(r)
	})
}

func writeSpokenSymbol(output *strings.Builder, spoken, rest string) {
	if previous, _ := utf8.DecodeLastRuneInString(output.String()); output.Len() != 0 &&
		!unicode.IsSpace(previous) && !strings.ContainsRune("([{“‘\"'", previous) {
		output.WriteByte(' ')
	}
	output.WriteString(spoken)
	if next, _ := utf8.DecodeRuneInString(rest); rest != "" &&
		!unicode.IsSpace(next) && !closingPunctuation(next) && next != '"' && next != '\'' {
		output.WriteByte(' ')
	}
}

func closingPunctuation(r rune) bool {
	return strings.ContainsRune(")]}.,;:!?%”’、。！？", r)
}
