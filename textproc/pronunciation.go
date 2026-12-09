package textproc

import (
	"sort"
	"strings"
	"unicode"
	"unicode/utf8"
)

func pronunciationReplacer(replacements map[string]string) func(string) string {
	if len(replacements) == 0 {
		return nil
	}
	terms := make(map[byte][]string)
	for term := range replacements {
		if term != "" {
			terms[term[0]] = append(terms[term[0]], term)
		}
	}
	for _, group := range terms {
		sort.Slice(group, func(i, j int) bool { return len(group[i]) > len(group[j]) })
	}

	return func(prose string) string {
		var output strings.Builder
		start := 0
		var previous rune
		for i := 0; i < len(prose); {
			r, size := utf8.DecodeRuneInString(prose[i:])
			if !wordCharacter(previous) {
				for _, term := range terms[prose[i]] {
					if !strings.HasPrefix(prose[i:], term) {
						continue
					}
					next, _ := utf8.DecodeRuneInString(prose[i+len(term):])
					if wordCharacter(next) {
						continue
					}
					output.WriteString(prose[start:i])
					output.WriteString(replacements[term])
					i += len(term)
					start = i
					r, _ = utf8.DecodeLastRuneInString(term)
					size = 0
					break
				}
			}
			previous = r
			i += size
		}
		if start == 0 {
			return prose
		}
		output.WriteString(prose[start:])
		return output.String()
	}
}

func wordCharacter(r rune) bool {
	return unicode.IsLetter(r) || unicode.IsNumber(r) || unicode.IsMark(r) || r == '_'
}
