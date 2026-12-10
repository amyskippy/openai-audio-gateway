package textproc

import (
	"sort"
	"strings"
	"unicode"
	"unicode/utf8"
)

type pronunciationTerm struct {
	text        string
	replacement string
	runeCount   int
}

func pronunciationReplacer(replacements map[string]string, ignoreCase bool) func(string) string {
	if len(replacements) == 0 {
		return nil
	}
	terms := make(map[rune][]pronunciationTerm)
	for text, replacement := range replacements {
		if text == "" {
			continue
		}
		first, _ := utf8.DecodeRuneInString(text)
		if ignoreCase {
			first = foldKey(first)
		}
		terms[first] = append(terms[first], pronunciationTerm{text, replacement, utf8.RuneCountInString(text)})
	}
	for _, group := range terms {
		sort.Slice(group, func(i, j int) bool {
			if group[i].runeCount != group[j].runeCount {
				return group[i].runeCount > group[j].runeCount
			}
			return group[i].text < group[j].text
		})
	}

	return func(prose string) string {
		var output strings.Builder
		start := 0
		var previous rune
		for i := 0; i < len(prose); {
			r, size := utf8.DecodeRuneInString(prose[i:])
			if !wordCharacter(previous) {
				key := r
				if ignoreCase {
					key = foldKey(key)
				}
				if length, replacement := matchPronunciation(prose[i:], terms[key], ignoreCase); length != 0 {
					output.WriteString(prose[start:i])
					output.WriteString(replacement)
					i += length
					start = i
					previous, _ = utf8.DecodeLastRuneInString(prose[:i])
					continue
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

func matchPronunciation(prose string, terms []pronunciationTerm, ignoreCase bool) (int, string) {
	var matched pronunciationTerm
	matchLength := 0
	for _, term := range terms {
		if matchLength != 0 && term.runeCount < matched.runeCount {
			break
		}
		length := pronunciationPrefixLength(prose, term, ignoreCase)
		if length == 0 {
			continue
		}
		next, _ := utf8.DecodeRuneInString(prose[length:])
		if wordCharacter(next) {
			continue
		}
		// An exact spelling wins among case-equivalent keys of the same length.
		if prose[:length] == term.text {
			return length, term.replacement
		}
		if matchLength == 0 {
			matched, matchLength = term, length
		}
	}
	return matchLength, matched.replacement
}

func pronunciationPrefixLength(prose string, term pronunciationTerm, ignoreCase bool) int {
	if strings.HasPrefix(prose, term.text) {
		return len(term.text)
	}
	if !ignoreCase {
		return 0
	}
	// EqualFold uses simple Unicode folding, so the rune count is fixed
	// even when equivalent spellings take different numbers of bytes.
	length := 0
	for range term.runeCount {
		_, size := utf8.DecodeRuneInString(prose[length:])
		if size == 0 {
			return 0
		}
		length += size
	}
	if strings.EqualFold(prose[:length], term.text) {
		return length
	}
	return 0
}

func foldKey(r rune) rune {
	if r < utf8.RuneSelf {
		return unicode.ToUpper(r)
	}
	key := r
	for next := unicode.SimpleFold(r); next != r; next = unicode.SimpleFold(next) {
		key = min(key, next)
	}
	return key
}

func wordCharacter(r rune) bool {
	return unicode.IsLetter(r) || unicode.IsNumber(r) || unicode.IsMark(r) || r == '_'
}
