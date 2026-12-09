// Package textproc prepares text for speech synthesis.
package textproc

import "strings"

type Options struct {
	Markdown         bool
	MarkdownPolicies MarkdownPolicies
	Filenames        bool
	Replacements     map[string]string
	PreserveTags     []string
}

// Process renders Markdown, speaks filename dots, then applies pronunciation rules.
func Process(input string, options Options) string {
	var tags map[string]struct{}
	if len(options.PreserveTags) != 0 {
		tags = make(map[string]struct{}, len(options.PreserveTags))
		for _, tag := range options.PreserveTags {
			tags[tag] = struct{}{}
		}
	}
	if options.Markdown {
		input = renderMarkdown(input, tags, options.MarkdownPolicies)
	}
	if !options.Filenames && len(options.Replacements) == 0 {
		return input
	}
	pronounce := pronunciationReplacer(options.Replacements)
	return mapProse(input, tags, func(prose string) string {
		if options.Filenames {
			prose = speakFilenameDots(prose)
		}
		if pronounce != nil {
			prose = pronounce(prose)
		}
		return prose
	})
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
