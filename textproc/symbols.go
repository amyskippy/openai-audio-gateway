package textproc

import (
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

func speakSymbols(input string) string {
	var output strings.Builder
	start := 0
	for i, r := range input {
		spoken, ok := spokenSymbols[r]
		if !ok || i < start {
			continue
		}
		end := i + utf8.RuneLen(r)
		switch selector, size := utf8.DecodeRuneInString(input[end:]); selector {
		case '\uFE0F':
			continue // Leave explicit emoji presentation to the emoji stage.
		case '\uFE0E':
			end += size
		}
		output.WriteString(input[start:i])
		start = end
		writeSpokenSymbol(&output, spoken, input[start:])
	}
	if start == 0 {
		return input
	}
	output.WriteString(input[start:])
	return output.String()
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
