package config

import (
	"cmp"
	"fmt"
	"maps"
	"slices"
	"strings"
	"unicode"

	"github.com/crawlingweapon/openai-audio-gateway/textproc"
)

// TextProcessing uses nil to distinguish inherited settings from explicit overrides.
type TextProcessing struct {
	Enabled       *bool         `yaml:"enabled"`
	Unicode       Unicode       `yaml:"unicode"`
	Markdown      Markdown      `yaml:"markdown"`
	Emoji         Emoji         `yaml:"emoji"`
	Filenames     Filenames     `yaml:"filenames"`
	Symbols       Symbols       `yaml:"symbols"`
	Pronunciation Pronunciation `yaml:"pronunciation"`
	PreserveTags  []string      `yaml:"preserve_tags"`
}

type Filenames struct {
	Enabled      *bool `yaml:"enabled"`
	SpeakHyphens *bool `yaml:"speak_hyphens"`
}

type Symbols struct {
	Enabled               *bool             `yaml:"enabled"`
	OmitURLScheme         *bool             `yaml:"omit_url_scheme"`
	SpeakAmbiguousSlashes *bool             `yaml:"speak_ambiguous_slashes"`
	Replacements          map[string]string `yaml:"replacements"`
}

type Unicode struct {
	Enabled *bool  `yaml:"enabled"`
	Form    string `yaml:"form"`
}

type Emoji struct {
	Mode string `yaml:"mode"`
}

type Markdown struct {
	Enabled                   *bool `yaml:"enabled"`
	AddFullStops              *bool `yaml:"add_full_stops"`
	textproc.MarkdownPolicies `yaml:",inline"`
}

type Pronunciation struct {
	Enabled       *bool             `yaml:"enabled"`
	CaseSensitive *bool             `yaml:"case_sensitive"`
	Replacements  map[string]string `yaml:"replacements"`
}

// TextProcessingFor resolves the shared settings and the selected preset's overrides.
func (t TTS) TextProcessingFor(preset Preset) (textproc.Options, bool) {
	base, override := t.TextProcessing, preset.TextProcessing
	enabled := textStageEnabled(base.Enabled, override.Enabled)
	options := textproc.Options{
		NormalizeUnicode:      textStageEnabled(base.Unicode.Enabled, override.Unicode.Enabled),
		Markdown:              textStageEnabled(base.Markdown.Enabled, override.Markdown.Enabled),
		MarkdownAddFullStops:  textStageEnabled(base.Markdown.AddFullStops, override.Markdown.AddFullStops),
		MarkdownPolicies:      mergeMarkdownPolicies(base.Markdown.MarkdownPolicies, override.Markdown.MarkdownPolicies),
		RemoveEmoji:           cmp.Or(override.Emoji.Mode, base.Emoji.Mode) == "remove",
		Filenames:             textStageEnabled(base.Filenames.Enabled, override.Filenames.Enabled),
		SpeakFilenameHyphens:  textStageEnabled(base.Filenames.SpeakHyphens, override.Filenames.SpeakHyphens),
		Symbols:               textStageEnabled(base.Symbols.Enabled, override.Symbols.Enabled),
		OmitURLScheme:         textStageEnabled(base.Symbols.OmitURLScheme, override.Symbols.OmitURLScheme),
		SpeakAmbiguousSlashes: textStageEnabled(base.Symbols.SpeakAmbiguousSlashes, override.Symbols.SpeakAmbiguousSlashes),
		PreserveTags:          base.PreserveTags,
	}
	if override.PreserveTags != nil {
		options.PreserveTags = override.PreserveTags
	}
	if options.Symbols {
		options.SymbolReplacements = base.Symbols.Replacements
		if len(override.Symbols.Replacements) != 0 {
			options.SymbolReplacements = make(map[string]string, len(base.Symbols.Replacements)+len(override.Symbols.Replacements))
			maps.Copy(options.SymbolReplacements, base.Symbols.Replacements)
			maps.Copy(options.SymbolReplacements, override.Symbols.Replacements)
		}
	}
	if textStageEnabled(base.Pronunciation.Enabled, override.Pronunciation.Enabled) {
		caseSensitive := cmp.Or(override.Pronunciation.CaseSensitive, base.Pronunciation.CaseSensitive)
		options.IgnorePronunciationCase = caseSensitive != nil && !*caseSensitive
		options.Replacements = base.Pronunciation.Replacements
		if override.Pronunciation.Replacements != nil {
			options.Replacements = override.Pronunciation.Replacements
		}
	}
	return options, enabled && (options.NormalizeUnicode || options.Markdown || options.RemoveEmoji ||
		options.Filenames || options.Symbols || len(options.Replacements) != 0)
}

func mergeMarkdownPolicies(base, override textproc.MarkdownPolicies) textproc.MarkdownPolicies {
	return textproc.MarkdownPolicies{
		Headings:        cmp.Or(override.Headings, base.Headings),
		Emphasis:        cmp.Or(override.Emphasis, base.Emphasis),
		Links:           cmp.Or(override.Links, base.Links),
		Images:          cmp.Or(override.Images, base.Images),
		CodeBlocks:      cmp.Or(override.CodeBlocks, base.CodeBlocks),
		InlineCode:      cmp.Or(override.InlineCode, base.InlineCode),
		Tables:          cmp.Or(override.Tables, base.Tables),
		Lists:           cmp.Or(override.Lists, base.Lists),
		Blockquotes:     cmp.Or(override.Blockquotes, base.Blockquotes),
		Strikethrough:   cmp.Or(override.Strikethrough, base.Strikethrough),
		HorizontalRules: cmp.Or(override.HorizontalRules, base.HorizontalRules),
	}
}

func textStageEnabled(base, override *bool) bool {
	if override != nil {
		return *override
	}
	return base != nil && *base
}

func (p TextProcessing) validate(path string) error {
	switch p.Unicode.Form {
	case "", "NFC":
	default:
		return fmt.Errorf("%s.unicode.form: unknown %q (want NFC)", path, p.Unicode.Form)
	}
	switch p.Emoji.Mode {
	case "", "preserve", "remove":
	default:
		return fmt.Errorf("%s.emoji.mode: unknown %q (want preserve or remove)", path, p.Emoji.Mode)
	}
	if err := p.Markdown.validate(path + ".markdown"); err != nil {
		return err
	}
	for key, value := range p.Symbols.Replacements {
		if key == "" || strings.ContainsFunc(key, unicode.IsSpace) {
			return fmt.Errorf("%s.symbols.replacements: expected a nonempty key without whitespace, got %q", path, key)
		}
		if strings.TrimSpace(value) == "" {
			return fmt.Errorf("%s.symbols.replacements: empty reading for %q", path, key)
		}
	}
	for term := range p.Pronunciation.Replacements {
		if term == "" || term != strings.TrimSpace(term) {
			return fmt.Errorf("%s.pronunciation.replacements: invalid term %q", path, term)
		}
	}
	for _, tag := range p.PreserveTags {
		if len(tag) < 3 || tag[0] != '[' || tag[len(tag)-1] != ']' ||
			strings.ContainsAny(tag[1:len(tag)-1], "[]\r\n") || strings.TrimSpace(tag[1:len(tag)-1]) == "" {
			return fmt.Errorf("%s.preserve_tags: expected a bracketed tag, got %q", path, tag)
		}
	}
	return nil
}

func (p Markdown) validate(path string) error {
	fields := []struct {
		name, value string
		allowed     []string
	}{
		{"headings", p.Headings, []string{"sentence", "preserve", "omit"}},
		{"emphasis", p.Emphasis, []string{"strip", "omit"}},
		{"links", p.Links, []string{"label", "url", "omit"}},
		{"images", p.Images, []string{"alt_text", "omit"}},
		{"code_blocks", p.CodeBlocks, []string{"omit", "preserve"}},
		{"inline_code", p.InlineCode, []string{"preserve", "verbalize", "omit"}},
		{"tables", p.Tables, []string{"omit", "narrate"}},
		{"lists", p.Lists, []string{"sentence", "preserve", "omit"}},
		{"blockquotes", p.Blockquotes, []string{"preserve", "omit"}},
		{"strikethrough", p.Strikethrough, []string{"omit", "preserve"}},
		{"horizontal_rules", p.HorizontalRules, []string{"pause", "omit"}},
	}
	for _, field := range fields {
		if field.value != "" && !slices.Contains(field.allowed, field.value) {
			return fmt.Errorf("%s.%s: unknown %q (want %s)", path, field.name, field.value, strings.Join(field.allowed, ", "))
		}
	}
	return nil
}
