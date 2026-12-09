// Package textproc prepares text for speech synthesis.
package textproc

import (
	"maps"
	"slices"
	"strings"

	"golang.org/x/text/unicode/norm"
)

type Options struct {
	NormalizeUnicode        bool
	Markdown                bool
	MarkdownAddFullStops    bool
	MarkdownPolicies        MarkdownPolicies
	RemoveEmoji             bool
	Filenames               bool
	SpeakFilenameHyphens    bool
	Symbols                 bool
	OmitURLScheme           bool
	SpeakAmbiguousSlashes   bool
	SymbolReplacements      map[string]string
	IgnorePronunciationCase bool
	Replacements            map[string]string
	PreserveTags            []string
}

// Process applies the enabled stages in speech order.
func Process(input string, options Options) string {
	if !options.Symbols {
		options.SymbolReplacements = nil
	}
	if options.NormalizeUnicode {
		input = norm.NFC.String(input)
		if len(options.SymbolReplacements) != 0 {
			options.SymbolReplacements = normalizeReplacements(options.SymbolReplacements)
		}
	}
	var tags map[string]struct{}
	if len(options.PreserveTags) != 0 {
		tags = make(map[string]struct{}, len(options.PreserveTags))
		for _, tag := range options.PreserveTags {
			if options.NormalizeUnicode {
				tag = norm.NFC.String(tag)
			}
			tags[tag] = struct{}{}
		}
	}
	filterEmoji := func(prose string) string {
		if options.RemoveEmoji {
			return mapProse(prose, tags, func(prose string) string {
				return removeEmoji(prose, options.SymbolReplacements)
			})
		}
		return prose
	}
	if options.Markdown {
		input = renderMarkdown(input, tags, options, filterEmoji)
		if options.NormalizeUnicode {
			// Rendering can join characters or introduce them through entities.
			input = norm.NFC.String(input)
		}
	} else {
		input = filterEmoji(input)
	}
	if !options.Filenames && !options.Symbols && len(options.Replacements) == 0 {
		return input
	}
	replacements := options.Replacements
	if options.NormalizeUnicode && len(replacements) != 0 {
		replacements = normalizeReplacements(replacements)
	}
	pronounce := pronunciationReplacer(replacements, options.IgnorePronunciationCase)
	symbols := newSymbolRules(options.SymbolReplacements, true)
	return mapProse(input, tags, func(prose string) string {
		if options.Filenames || options.Symbols {
			prose = speakSymbolsAndReferences(prose, options, symbols)
		}
		if pronounce != nil {
			prose = pronounce(prose)
		}
		return prose
	})
}

func normalizeReplacements(replacements map[string]string) map[string]string {
	normalized := make(map[string]string, len(replacements))
	for _, term := range slices.Sorted(maps.Keys(replacements)) {
		key := norm.NFC.String(term)
		// Prefer a key already spelled in NFC. Otherwise use the first key
		// in lexical order so equivalent spellings cannot vary by request.
		if _, exists := normalized[key]; !exists || term == key {
			normalized[key] = norm.NFC.String(replacements[term])
		}
	}
	return normalized
}

func mapProse(input string, tags map[string]struct{}, transform func(string) string) string {
	if len(tags) == 0 {
		return transform(input)
	}
	var output strings.Builder
	start := 0
	for i := 0; i < len(input); {
		offset := strings.IndexByte(input[i:], '[')
		if offset < 0 {
			break
		}
		i += offset
		if n := tagLength(input[i:], tags); n != 0 {
			output.WriteString(transform(input[start:i]))
			output.WriteString(input[i : i+n])
			i += n
			start = i
		} else {
			i++
		}
	}
	if start == 0 {
		return transform(input)
	}
	output.WriteString(transform(input[start:]))
	return output.String()
}

// tagLength reports the length of the configured tag at the start of text.
func tagLength(text string, tags map[string]struct{}) int {
	if len(tags) == 0 || text == "" || text[0] != '[' {
		return 0
	}
	end := strings.IndexAny(text[1:], "[]\r\n") + 1
	if end > 0 && text[end] == ']' {
		if _, ok := tags[text[:end+1]]; ok {
			return end + 1
		}
	}
	return 0
}
