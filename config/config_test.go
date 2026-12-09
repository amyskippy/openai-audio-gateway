package config

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

const minimal = `
version: 1
listen:
  port: 8086
upstreams:
  - name: asr
    url: http://127.0.0.1:8084/v1
  - name: tts
    url: http://127.0.0.1:8085/v1
stt:
  upstreams: [asr]
  default_model: default/asr
tts:
  upstreams: [tts]
  default_model: default/tts
  presets:
    - id: voice/warm
      model: qwen3-tts
      voice: voicea
`

func write(t *testing.T, content string) string {
	t.Helper()
	path := filepath.Join(t.TempDir(), "config.yaml")
	if err := os.WriteFile(path, []byte(content), 0o600); err != nil {
		t.Fatal(err)
	}
	return path
}

func TestLoadMinimal(t *testing.T) {
	cfg, err := Load(write(t, minimal))
	if err != nil {
		t.Fatalf("load: %v", err)
	}
	if cfg.Listen.Port != 8086 {
		t.Errorf("port = %d", cfg.Listen.Port)
	}
	if cfg.STT.Transcode != "auto" {
		t.Errorf("stt.transcode default = %q, want auto", cfg.STT.Transcode)
	}
	if cfg.STT.SampleRate != 16000 || cfg.STT.Channels != 1 {
		t.Errorf("ffmpeg defaults = %d/%d", cfg.STT.SampleRate, cfg.STT.Channels)
	}
	if cfg.TTS.ResponseFormatIfUnspecified != "passthrough" {
		t.Errorf("response format default = %q", cfg.TTS.ResponseFormatIfUnspecified)
	}
	if cfg.TTS.Streaming != nil {
		t.Errorf("streaming must be opt-in, got %+v", cfg.TTS.Streaming)
	}
	if cfg.Upstreams[0].TimeoutSeconds != 600 {
		t.Errorf("timeout default = %d", cfg.Upstreams[0].TimeoutSeconds)
	}
	if len(cfg.TTS.Presets) != 1 || cfg.TTS.Presets[0].ID != "voice/warm" {
		t.Errorf("presets = %+v", cfg.TTS.Presets)
	}
}

func TestLoadTTSStreaming(t *testing.T) {
	cfg, err := Load(write(t, minimal+"  streaming: {sample_rate: 24000, channels: 1}\n"))
	if err != nil {
		t.Fatal(err)
	}
	if cfg.TTS.Streaming == nil || cfg.TTS.Streaming.SampleRate != 24000 || cfg.TTS.Streaming.Channels != 1 {
		t.Fatalf("unexpected PCM format: %+v", cfg.TTS.Streaming)
	}
}

func TestTTSTextProcessingPresetOverrides(t *testing.T) {
	content := minimal + `      text_processing:
        unicode: {enabled: false}
        markdown: {enabled: false}
        emoji: {mode: preserve}
        filenames: {enabled: false}
        symbols: {enabled: false}
        pronunciation: {replacements: {}}
        preserve_tags: []
    - id: raw
      model: qwen3-tts
      text_processing: {enabled: false}
    - id: narrator
      model: qwen3-tts
      text_processing:
        markdown: {headings: omit, tables: narrate, inline_code: verbalize, add_full_stops: false}
        emoji: {mode: preserve}
        filenames: {speak_hyphens: false}
        pronunciation: {case_sensitive: true}
        symbols:
          omit_url_scheme: false
          speak_ambiguous_slashes: false
          replacements: {"→": "leads to"}
  text_processing:
    enabled: true
    unicode: {enabled: true, form: NFC}
    markdown: {enabled: true, headings: preserve, links: url, add_full_stops: true}
    emoji: {mode: remove}
    filenames: {enabled: true, speak_hyphens: true}
    symbols:
      enabled: true
      omit_url_scheme: true
      speak_ambiguous_slashes: true
      replacements: {"→": "to", "!=": "does not equal"}
    pronunciation:
      enabled: true
      case_sensitive: false
      replacements: {TTS: T T S}
    preserve_tags: ['[laugh]']
`
	cfg, err := Load(write(t, content))
	if err != nil {
		t.Fatal(err)
	}
	options, enabled := cfg.TTS.TextProcessingFor(Preset{})
	if !enabled || !options.Markdown || !options.MarkdownAddFullStops || !options.Filenames || !options.SpeakFilenameHyphens ||
		!options.NormalizeUnicode || !options.RemoveEmoji ||
		!options.Symbols || !options.OmitURLScheme || !options.SpeakAmbiguousSlashes ||
		options.SymbolReplacements["→"] != "to" ||
		!options.IgnorePronunciationCase || options.Replacements["TTS"] != "T T S" || len(options.PreserveTags) != 1 {
		t.Fatalf("global settings: enabled=%v, options=%+v", enabled, options)
	}
	options, enabled = cfg.TTS.TextProcessingFor(cfg.TTS.Presets[0])
	if enabled || options.Markdown || options.Filenames || options.NormalizeUnicode || options.RemoveEmoji ||
		options.Symbols || len(options.Replacements) != 0 || len(options.PreserveTags) != 0 {
		t.Fatalf("override settings: enabled=%v, options=%+v", enabled, options)
	}
	if _, enabled := cfg.TTS.TextProcessingFor(cfg.TTS.Presets[1]); enabled {
		t.Fatal("raw preset enables processing")
	}
	options, enabled = cfg.TTS.TextProcessingFor(cfg.TTS.Presets[2])
	if !enabled || !options.Markdown || options.MarkdownAddFullStops || !options.NormalizeUnicode || options.RemoveEmoji || !options.Symbols ||
		!options.Filenames || options.SpeakFilenameHyphens ||
		options.OmitURLScheme || options.SpeakAmbiguousSlashes || options.MarkdownPolicies.Headings != "omit" ||
		options.SymbolReplacements["→"] != "leads to" || options.SymbolReplacements["!="] != "does not equal" ||
		options.MarkdownPolicies.Links != "url" || options.MarkdownPolicies.Tables != "narrate" ||
		options.MarkdownPolicies.InlineCode != "verbalize" ||
		options.IgnorePronunciationCase || options.Replacements["TTS"] != "T T S" {
		t.Fatalf("narrator settings: enabled=%v, options=%+v", enabled, options)
	}
	if cfg.TTS.TextProcessing.Symbols.Replacements["→"] != "to" {
		t.Fatal("preset override changed global replacements")
	}
}

func TestUnknownKeyRejected(t *testing.T) {
	bad := strings.Replace(minimal, "listen:", "listne:\n  port: 8086\nlisten_was:", 1)
	// typo'd top-level key must fail loudly
	if _, err := Load(write(t, "version: 1\nupstrems: []\n")); err == nil {
		t.Fatal("expected unknown-key error, got nil")
	}
	_ = bad
}

func TestValidationErrors(t *testing.T) {
	cases := map[string]string{
		"no upstreams":              "version: 1\nstt: {upstreams: [x], default_model: m}\ntts: {upstreams: [x], default_model: m}\n",
		"bad url":                   strings.Replace(minimal, "http://127.0.0.1:8084/v1", "ftp://nope", 1),
		"unknown ref":               strings.Replace(minimal, "upstreams: [asr]", "upstreams: [ghost]", 1),
		"bad transcode":             strings.Replace(minimal, "  default_model: default/asr", "  default_model: default/asr\n  transcode: sometimes", 1),
		"dup preset":                minimal + "      - id: voice/warm\n        model: x\n",
		"bad version":               strings.Replace(minimal, "version: 1", "version: 99", 1),
		"bad PCM rate":              minimal + "  streaming: {channels: 1}\n",
		"bad channels":              minimal + "  streaming: {sample_rate: 24000, channels: 3}\n",
		"empty pronunciation term":  minimal + "  text_processing: {pronunciation: {replacements: {'': ignored}}}\n",
		"bad preset tag":            minimal + "      text_processing: {preserve_tags: [sigh]}\n",
		"unknown Markdown key":      minimal + "  text_processing: {markdown: {link: url}}\n",
		"invalid Markdown policy":   minimal + "  text_processing: {markdown: {tables: preserve}}\n",
		"invalid preset policy":     minimal + "      text_processing: {markdown: {headings: narrate}}\n",
		"unsupported Unicode form":  minimal + "  text_processing: {unicode: {enabled: true, form: NFKC}}\n",
		"unknown preset emoji mode": minimal + "      text_processing: {emoji: {mode: unknown}}\n",
	}
	for name, content := range cases {
		if _, err := Load(write(t, content)); err == nil {
			t.Errorf("%s: expected error, got nil", name)
		}
	}
}

func TestGeneratedKeyLifecycle(t *testing.T) {
	path := write(t, strings.Replace(minimal, "listen:", "auth:\n  auto_generate: true\n  keys_file: gen.yaml\nlisten:", 1))
	cfg, err := Load(path)
	if err != nil {
		t.Fatalf("load: %v", err)
	}
	if len(cfg.Auth.Keys) != 1 {
		t.Fatalf("expected generated key, got %d", len(cfg.Auth.Keys))
	}
	if len(cfg.Auth.Keys[0].Value) < 32 {
		t.Errorf("generated key too short: %d", len(cfg.Auth.Keys[0].Value))
	}
	// key file must be 0600 and reload stable (same key, not regenerated)
	genPath := filepath.Join(filepath.Dir(path), "gen.yaml")
	st, err := os.Stat(genPath)
	if err != nil {
		t.Fatalf("keys file: %v", err)
	}
	if st.Mode().Perm() != 0o600 {
		t.Errorf("keys file mode = %v, want 0600", st.Mode().Perm())
	}
	cfg2, err := Load(path)
	if err != nil {
		t.Fatalf("reload: %v", err)
	}
	if cfg2.Auth.Keys[0].Value != cfg.Auth.Keys[0].Value {
		t.Error("key regenerated instead of reloaded")
	}
}

func TestHardcodedKeysWithLabels(t *testing.T) {
	content := strings.Replace(minimal, "listen:", `auth:
  keys:
    - value: aaa
      label: owui
    - value: bbb
listen:
`, 1)
	cfg, err := Load(write(t, content))
	if err != nil {
		t.Fatal(err)
	}
	if cfg.Auth.Keys[1].Label != "key1" {
		t.Errorf("default label = %q, want key1", cfg.Auth.Keys[1].Label)
	}
}

func TestEndpoint(t *testing.T) {
	cfg, err := Load(write(t, minimal))
	if err != nil {
		t.Fatal(err)
	}
	if got := cfg.Endpoint(); got != "0.0.0.0:8086" {
		t.Errorf("Endpoint() = %q", got)
	}
}
