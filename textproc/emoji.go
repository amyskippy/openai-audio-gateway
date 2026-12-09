package textproc

import (
	"strings"
	"unicode/utf8"

	"github.com/forPelevin/gomoji"
	"github.com/rivo/uniseg"
)

func removeEmoji(input string, symbols map[string]string) string {
	if len(input) == utf8.RuneCountInString(input) {
		return input
	}
	var output strings.Builder
	start, removedAt := 0, -1
	clusters := uniseg.NewGraphemes(input)
	for clusters.Next() {
		offset, _ := clusters.Positions()
		if isEmojiCluster(clusters.Str(), symbols) {
			if removedAt < 0 {
				removedAt = offset
			}
			continue
		}
		if removedAt < 0 {
			continue
		}
		before := input[start:removedAt]
		next, _ := utf8.DecodeRuneInString(input[offset:])
		if next == ' ' || next == '\t' || next == '\n' || next == '\r' || closingPunctuation(next) {
			before = strings.TrimRight(before, " \t")
		}
		output.WriteString(before)
		previous, _ := utf8.DecodeLastRuneInString(before)
		if wordCharacter(previous) && wordCharacter(next) {
			output.WriteByte(' ')
		}
		start, removedAt = offset, -1
	}
	if removedAt >= 0 {
		output.WriteString(input[start:removedAt])
	} else {
		if start == 0 {
			return input
		}
		output.WriteString(input[start:])
	}
	return output.String()
}

func isEmojiCluster(cluster string, symbols map[string]string) bool {
	if strings.ContainsRune(cluster, '\uFE0E') {
		return false // Explicit text presentation.
	}
	key := strings.ReplaceAll(cluster, "\uFE0F", "")
	if key == cluster {
		r, size := utf8.DecodeRuneInString(cluster)
		_, builtin := spokenSymbols[r]
		if _, configured := symbols[cluster]; size == len(cluster) && (builtin || configured) {
			return false // Text symbols such as © and ↔ also have emoji forms.
		}
	}
	_, err := gomoji.GetInfo(key)
	return err == nil
}
