package config

import (
	"fmt"
	"strings"

	"github.com/crawlingweapon/openai-audio-gateway/textproc"
)

// TextProcessing uses nil to distinguish inherited settings from explicit overrides.
type TextProcessing struct {
	Enabled       *bool         `yaml:"enabled"`
	Markdown      TextStage     `yaml:"markdown"`
	Filenames     TextStage     `yaml:"filenames"`
	Pronunciation Pronunciation `yaml:"pronunciation"`
	PreserveTags  []string      `yaml:"preserve_tags"`
}

type TextStage struct {
	Enabled *bool `yaml:"enabled"`
}

type Pronunciation struct {
	Enabled      *bool             `yaml:"enabled"`
	Replacements map[string]string `yaml:"replacements"`
}

// TextProcessingFor resolves the shared settings and the selected preset's overrides.
func (t TTS) TextProcessingFor(preset Preset) (textproc.Options, bool) {
	base, override := t.TextProcessing, preset.TextProcessing
	enabled := textStageEnabled(base.Enabled, override.Enabled)
	options := textproc.Options{
		Markdown:     textStageEnabled(base.Markdown.Enabled, override.Markdown.Enabled),
		Filenames:    textStageEnabled(base.Filenames.Enabled, override.Filenames.Enabled),
		PreserveTags: base.PreserveTags,
	}
	if override.PreserveTags != nil {
		options.PreserveTags = override.PreserveTags
	}
	if textStageEnabled(base.Pronunciation.Enabled, override.Pronunciation.Enabled) {
		options.Replacements = base.Pronunciation.Replacements
		if override.Pronunciation.Replacements != nil {
			options.Replacements = override.Pronunciation.Replacements
		}
	}
	return options, enabled && (options.Markdown || options.Filenames || len(options.Replacements) != 0)
}

func textStageEnabled(base, override *bool) bool {
	if override != nil {
		return *override
	}
	return base != nil && *base
}

func (p TextProcessing) validate(path string) error {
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
