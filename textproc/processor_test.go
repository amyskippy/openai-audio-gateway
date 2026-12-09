package textproc

import "testing"

func TestMarkdownRendersSpeech(t *testing.T) {
	input := "# GPU requirements 🚀\n\n" +
		"The **RTX 5090** has 32GB of VRAM &amp; works with \\*literal asterisks\\*.\n\n" +
		"- Supports `C++`\n- See [the docs](https://example.org)\n  - Nested item!\n\n" +
		"---\n\n> ![Diagram](image.png)\n\n" +
		"~~Skipped~~<em>Spoken</em><br>next line.\n\n" +
		"| GPU | Cost |\n| --- | --- |\n| GPU | $20 |\n\n" +
		"```bash\ndocker compose up\n```\n\n    indented code\n"
	want := "GPU requirements 🚀.\n\nThe RTX 5090 has 32GB of V RAM & works with *literal asterisks*.\n\n" +
		"Supports C plus plus.\n\nSee the docs.\n\nNested item!\n\nDiagram\n\nSpoken next line."
	options := Options{
		Markdown:     true,
		Replacements: map[string]string{"VRAM": "V RAM", "C++": "C plus plus"},
	}
	for _, policies := range []MarkdownPolicies{
		{},
		{
			Headings: "sentence", Emphasis: "strip", Links: "label", Images: "alt_text",
			CodeBlocks: "omit", InlineCode: "preserve", Tables: "omit", Lists: "sentence",
			Blockquotes: "preserve", Strikethrough: "omit", HorizontalRules: "pause",
		},
	} {
		options.MarkdownPolicies = policies
		if got := Process(input, options); got != want {
			t.Fatalf("policies %+v: got %q, want %q", policies, got, want)
		}
	}
}

func TestMarkdownElementPolicies(t *testing.T) {
	for _, tc := range []struct {
		name, input, want string
		policies          MarkdownPolicies
	}{
		{"heading text", "# Heading\n\n## Already?", "Heading\n\nAlready?", MarkdownPolicies{Headings: "preserve"}},
		{"omit heading", "# Heading\n\nWords", "Words", MarkdownPolicies{Headings: "omit"}},
		{"omit emphasis", "**Secret** Public", "Public", MarkdownPolicies{Emphasis: "omit"}},
		{"link destinations", "[Docs](https://example.org) and <https://example.net> and www.example.com",
			"https://example.org and https://example.net and http://www.example.com", MarkdownPolicies{Links: "url"}},
		{"omit links", "[Docs](https://example.org)\n\n<https://example.org>\n\nWords",
			"Words", MarkdownPolicies{Links: "omit"}},
		{"omit images", "![Picture](image.png) Words", "Words", MarkdownPolicies{Images: "omit"}},
		{"keep code blocks", "```sh\n  echo a\n```\n\n    echo b\n", "  echo a\n\necho b", MarkdownPolicies{CodeBlocks: "preserve"}},
		{"omit inline code", "`code` Words", "Words", MarkdownPolicies{InlineCode: "omit"}},
		{"narrate table", "| GPU | **Cost** |\n| --- | --- |\n| [RTX](/rtx) | $20 |\n| Other | |",
			"GPU: RTX. Cost: $20.\n\nGPU: Other.", MarkdownPolicies{Tables: "narrate"}},
		{"narrate table headings", "| GPU | Cost |\n| --- | --- |", "GPU. Cost.", MarkdownPolicies{Tables: "narrate"}},
		{"list text", "1. First\n   - Nested\n2. Next?", "First\n\nNested\n\nNext?", MarkdownPolicies{Lists: "preserve"}},
		{"omit lists", "- List\n  - Nested\n\nWords", "Words", MarkdownPolicies{Lists: "omit"}},
		{"omit blockquotes", "> Quote\n> > Nested\n\nWords", "Words", MarkdownPolicies{Blockquotes: "omit"}},
		{"keep struck-out text", "~~Crossed out~~ text", "Crossed out text", MarkdownPolicies{Strikethrough: "preserve"}},
		{"rule pause", "Before.\n\n---\n\nAfter.", "Before.\n\nAfter.", MarkdownPolicies{HorizontalRules: "pause"}},
		{"omit rule", "Before.\n\n---\n\nAfter.", "Before. After.", MarkdownPolicies{HorizontalRules: "omit"}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			options := Options{Markdown: true, MarkdownPolicies: tc.policies}
			if got := Process(tc.input, options); got != tc.want {
				t.Errorf("got %q, want %q", got, tc.want)
			}
		})
	}
}

func TestMarkdownAddsFullStopsToRenderedParagraphs(t *testing.T) {
	input := "## Two layers of fix\n\n" +
		"**1. Prompt-level (cheap, do this first)**\n\n" +
		"System prompt for the TTS-facing model: *\"Respond in plain prose suitable for text-to-speech. No markdown, no lists, no code blocks unless asked to read code aloud.\"* " +
		"This solves 80% of cases and costs nothing. It's not 100% reliable, so you still want a sanitizer as a backstop.\n\n" +
		"**2. A normalizer pass in front of the TTS**"
	want := "Two layers of fix.\n\n" +
		"1. Prompt-level (cheap, do this first).\n\n" +
		"System prompt for the TTS-facing model: \"Respond in plain prose suitable for text-to-speech. No markdown, no lists, no code blocks unless asked to read code aloud.\" " +
		"This solves 80% of cases and costs nothing. It's not 100% reliable, so you still want a sanitizer as a backstop.\n\n" +
		"2. A normalizer pass in front of the TTS."
	if got := Process(input, Options{Markdown: true, MarkdownAddFullStops: true}); got != want {
		t.Errorf("got %q, want %q", got, want)
	}
	if got := Process("**1. Prompt-level**", Options{Markdown: true}); got != "1. Prompt-level" {
		t.Errorf("default rendering changed: %q", got)
	}
}

func TestMarkdownVerbalizesInlineCodeWithoutReadingMarkdownMarkers(t *testing.T) {
	input := "`- item`\n\n`1.`\n\n`| table |`\n\n" +
		"1. Numbered item\n\n- List item\n\n" +
		"| Heading |\n| --- |\n| Row |\n\n```text\n- raw\n```"
	want := "dash item\n\n1 dot\n\npipe table pipe\n\nNumbered item.\n\nList item."
	options := Options{Markdown: true, MarkdownPolicies: MarkdownPolicies{InlineCode: "verbalize"}}
	if got := Process(input, options); got != want {
		t.Fatalf("got %q, want %q", got, want)
	}
	options.MarkdownPolicies.CodeBlocks = "preserve"
	if got := Process(input, options); got != want+"\n\n- raw" {
		t.Fatalf("preserved code block changed: %q", got)
	}
	prose := "Read `nemo_text_processing` and `x_y/2`."
	if got, want := Process(prose, options), "Read nemo underscore text underscore processing and x, underscore y, slash 2."; got != want {
		t.Fatalf("inline code in prose got %q, want %q", got, want)
	}
}

func TestVerbalizedInlineCodePausesBetweenSymbols(t *testing.T) {
	options := Options{Markdown: true, MarkdownPolicies: MarkdownPolicies{InlineCode: "verbalize"}}
	for _, tc := range []struct{ input, want string }{
		{"```` ```blocks``` ````", "backtick, backtick, backtick blocks backtick, backtick, backtick"},
		{"`word_on_test`", "word, underscore on, underscore test"},
		{"`word_off_test`", "word, underscore off, underscore test"},
		{"`word_live_test`", "word underscore live underscore test"},
		{"`word_two words_test`", "word underscore two words underscore test"},
		{"`word_on_`", "word, underscore on, underscore"},
		{"`word__on_test`", "word underscore, underscore on, underscore test"},
		{"`word _ on _ test`", "word, underscore on, underscore test"},
		{"`word_猫猫猫_test`", "word, underscore 猫猫猫, underscore test"},
		{"word_on_test", "word_on_test"},
	} {
		if got := Process(tc.input, options); got != tc.want {
			t.Errorf("input %q: got %q, want %q", tc.input, got, tc.want)
		}
	}
}

func TestMarkdownAddsFullStopsOnlyAtExplicitBreaks(t *testing.T) {
	input := "Soft\nwrap  \n   🚀  \n\"Question?\"\\\nThird<br>Wait…<br>End"
	want := "Soft wrap. \"Question?\" Third. Wait… End."
	if got := Process(input, Options{Markdown: true, MarkdownAddFullStops: true, RemoveEmoji: true}); got != want {
		t.Errorf("got %q, want %q", got, want)
	}
}

func TestMarkdownFullStopsRespectHeadingListAndCodePolicies(t *testing.T) {
	input := "# Heading\n\n- List item  \n  Hard break\n\n```sh\necho example\n```"
	options := Options{
		Markdown: true, MarkdownAddFullStops: true,
		MarkdownPolicies: MarkdownPolicies{Headings: "preserve", Lists: "preserve", CodeBlocks: "preserve"},
	}
	if got, want := Process(input, options), "Heading\n\nList item Hard break\n\necho example"; got != want {
		t.Errorf("got %q, want %q", got, want)
	}
}

func TestPronunciationUsesLongestWholeTermsAndProtectsTags(t *testing.T) {
	input := "C++ C C++17 VRAM VRAM2 caféVRAM audio.cpp audio.cpp. [laugh] laugh"
	options := Options{
		Replacements: map[string]string{
			"C": "see", "C++": "C plus plus", "C++17": "C plus plus seventeen", "VRAM": "V RAM",
			"audio": "audio only", "audio.cpp": "audio C P P", "laugh": "giggle", "[laugh] laugh": "replace cue",
		},
		PreserveTags: []string{"[laugh]"},
	}
	want := "C plus plus see C plus plus seventeen V RAM VRAM2 caféVRAM audio C P P audio C P P. [laugh] giggle"
	if got := Process(input, options); got != want {
		t.Errorf("got %q, want %q", got, want)
	}
}

func TestPronunciationCaseSensitivity(t *testing.T) {
	options := Options{
		Replacements: map[string]string{
			"yaml": "yammel", "TTS": "T T S", "TTS engine": "speech engine",
			"K": "kelvin", "σ": "sigma", "pause": "break",
		},
		PreserveTags: []string{"[pause]"},
	}
	input := "YAML, yaml, yaml2, TtS ENGINE, TTS, K, ς [pause]."
	if got, want := Process(input, options), "YAML, yammel, yaml2, TtS ENGINE, T T S, K, ς [pause]."; got != want {
		t.Fatalf("case-sensitive processing got %q, want %q", got, want)
	}
	options.IgnorePronunciationCase = true
	if got, want := Process(input, options), "yammel, yammel, yaml2, speech engine, T T S, kelvin, sigma [pause]."; got != want {
		t.Fatalf("case-insensitive processing got %q, want %q", got, want)
	}
}

func TestCaseInsensitivePronunciationPrefersExactSpelling(t *testing.T) {
	options := Options{
		IgnorePronunciationCase: true,
		Replacements:            map[string]string{"TTS": "initialism", "tts": "lowercase", "TTS engine": "speech engine"},
	}
	if got, want := Process("tts TTS TtS tts ENGINE", options), "lowercase initialism initialism speech engine"; got != want {
		t.Fatalf("got %q, want %q", got, want)
	}
}

func TestMarkdownPreservesConfiguredTagsAndLiteralReferences(t *testing.T) {
	input := "**[laugh]** [ordinary] &amp;lt; \\&amp; &#x1F680; `&amp;`\n\n" +
		"[laugh]: https://example.org\n[ordinary]: https://example.org"
	want := "[laugh] ordinary &lt; &amp; 🚀 &amp;"
	if got := Process(input, Options{Markdown: true, PreserveTags: []string{"[laugh]"}}); got != want {
		t.Errorf("got %q, want %q", got, want)
	}
}

func TestFilenameDotsBeforePronunciation(t *testing.T) {
	input := "Read `file.yaml`, **file.data.name**, and example.config.txt. Keep [voice.en]."
	want := "Read file dot yammel, file dot data dot name, and example dot config dot txt. Keep [voice.en]."
	got := Process(input, Options{
		Markdown:     true,
		Filenames:    true,
		Replacements: map[string]string{"yaml": "yammel", "file.yaml": "whole filename"},
		PreserveTags: []string{"[voice.en]"},
	})
	if got != want {
		t.Fatalf("got %q, want %q", got, want)
	}
}

func TestFilenameDotsKeepNumbersAndNetworkAddresses(t *testing.T) {
	input := "Use 3.14, v1.2.3, 192.0.2.1, https://example.test/a.txt, first.last@example.test, ...\n" +
		"Open .env, résumé.7z, file.001, 'file name.yaml', and path/to/archive.tar.gz."
	want := "Use 3.14, v1.2.3, 192.0.2.1, https://example.test/a.txt, first.last@example.test, ...\n" +
		"Open dot env, résumé dot 7z, file dot 001, 'file name dot yaml', and path/to/archive dot tar dot gz."
	if got := Process(input, Options{Filenames: true}); got != want {
		t.Fatalf("got %q, want %q", got, want)
	}
	if got := Process(input, Options{}); got != input {
		t.Fatalf("disabled processing changed input: %q", got)
	}
}

func TestFilenameHyphensBeforePronunciation(t *testing.T) {
	input := "Open `aml-results.csv`, `/tmp/aml--archive.csv`, and .aml-results.csv. " +
		"Keep well-known, 1.5, v1.2.3, and https://example.org/aml-results.csv."
	want := "Open A M L dash results dot C S V, slash tmp slash A M L dash dash archive dot C S V, and dot A M L dash results dot C S V. " +
		"Keep well-known, 1.5, v1.2.3, and https: slash slash example.org slash A M L-results.C S V."
	options := Options{
		Markdown: true, Symbols: true, Filenames: true, SpeakFilenameHyphens: true,
		Replacements: map[string]string{"aml": "A M L", "csv": "C S V"},
	}
	if got := Process(input, options); got != want {
		t.Fatalf("got %q, want %q", got, want)
	}
	if got := Process("aml-results.csv", Options{Filenames: true}); got != "aml-results dot csv" {
		t.Fatalf("default filename processing got %q", got)
	}
}

func TestUnicodeNormalizationForMarkdownPronunciationAndTags(t *testing.T) {
	input := "**Cafe\u0301** ve&#x301;lo [cue\u0301] 🚀 Ａ ①"
	options := Options{
		NormalizeUnicode: true,
		Markdown:         true,
		Replacements:     map[string]string{"Café": "coffee", "ve\u0301lo": "bike", "cué": "changed"},
		PreserveTags:     []string{"[cué]"},
	}
	want := "coffee bike [cué] 🚀 Ａ ①"
	if got := Process(input, options); got != want {
		t.Fatalf("got %q, want %q", got, want)
	}
	options.NormalizeUnicode = false
	if got := Process("Cafe\u0301", options); got != "Cafe\u0301" {
		t.Fatalf("disabled normalization changed input: %q", got)
	}
}

func TestUnicodePronunciationPrefersCanonicalKey(t *testing.T) {
	options := Options{
		NormalizeUnicode: true,
		Replacements:     map[string]string{"Café": "canonical", "Cafe\u0301": "decomposed"},
	}
	if got := Process("Cafe\u0301 Café", options); got != "canonical canonical" {
		t.Fatalf("unexpected pronunciation: %q", got)
	}
}

func TestRemoveEmojiClustersBeforePronunciation(t *testing.T) {
	input := "# GPU 🚀\n\nHi👩🏽‍💻🇬🇧1️⃣world! [🚀] © ©️. 神\U000E0100"
	options := Options{
		Markdown:     true,
		RemoveEmoji:  true,
		Replacements: map[string]string{"world": "there"},
		PreserveTags: []string{"[🚀]"},
	}
	want := "GPU.\n\nHi there! [🚀] ©. 神\U000E0100"
	if got := Process(input, options); got != want {
		t.Fatalf("got %q, want %q", got, want)
	}
	for _, emojiOnly := range []string{"👍🏽🇬🇧", "# 🚀", "- 🚀", "| emoji |\n| --- |\n| &#x1F680; |"} {
		options.MarkdownPolicies.Tables = "narrate"
		if got := Process(emojiOnly, options); got != "" {
			t.Errorf("expected %q to be removed, got %q", emojiOnly, got)
		}
	}
}

func TestSpeakTechnicalSymbols(t *testing.T) {
	input := "Cafe\u0301🚀→(3×4) ≥ 10±2, ©︎ Example™. ↔️ [A→B] C++ £2.50 v1.2.3"
	options := Options{
		NormalizeUnicode: true,
		RemoveEmoji:      true,
		Symbols:          true,
		PreserveTags:     []string{"[A→B]"},
		Replacements:     map[string]string{"C++": "C plus plus", "right arrow": "goes to"},
	}
	want := "Café goes to (3 times 4) greater than or equal to 10 plus or minus 2, copyright Example trademark. [A→B] C plus plus £2.50 v1.2.3"
	if got := Process(input, options); got != want {
		t.Fatalf("got %q, want %q", got, want)
	}
	options.RemoveEmoji = false
	if got := Process("↔️", options); got != "↔️" {
		t.Fatalf("expected explicit emoji presentation to be preserved, got %q", got)
	}
}

func TestReadSlashInContext(t *testing.T) {
	for _, tc := range []struct {
		input, want string
	}{
		{"(8/2), -9 / 3, 3.5/ 2, and 12 /-4.", "(8 divided by 2), -9 divided by 3, 3.5 divided by 2, and 12 divided by -4."},
		{"Read /etc/hosts, src/file.yaml, ./bin, ../config, ~/notes, C:/Temp and docs/.",
			"Read slash etc slash hosts, src slash file dot yammel, . slash bin, .. slash config, ~ slash notes, C: slash Temp and docs slash."},
		{"See https://example.org/docs?a=8/2.", "See https: slash slash example.org slash docs?a=8 slash 2."},
		{"Available 24/7 since 2026/12/09. Try A/B, and/or, and docs/readme.", "Available 24/7 since 2026/12/09. Try A/B, and/or, and docs/readme."},
		{"24 / 7 is division.\n2\n/\n4", "24 divided by 7 is division.\n2\n/\n4"},
		{"The cue [8/2] stays.", "The cue [8/2] stays."},
	} {
		options := Options{Symbols: true, Filenames: true, Replacements: map[string]string{"yaml": "yammel"}, PreserveTags: []string{"[8/2]"}}
		if got := Process(tc.input, options); got != tc.want {
			t.Errorf("input %q\ngot  %q\nwant %q", tc.input, got, tc.want)
		}
	}
	if got := Process("8/2 src/file.yaml", Options{Filenames: true}); got != "8/2 src/file dot yaml" {
		t.Errorf("disabled symbols changed slash handling: %q", got)
	}
}

func TestOmitURLSchemePreservesSlashContext(t *testing.T) {
	options := Options{Markdown: true, Filenames: true, Symbols: true, OmitURLScheme: true}
	input := "See [the guide](https://example.org/docs) or <https://example.org/docs>.\n\n" +
		"(`HTTP://example.org`), `https://example.org/8/2`, `C://Temp`, and 8/2."
	want := "See the guide or example.org slash docs.\n\n" +
		"(example.org), example.org slash 8 slash 2, C: slash slash Temp, and 8 divided by 2."
	if got := Process(input, options); got != want {
		t.Fatalf("got %q, want %q", got, want)
	}
	options.MarkdownPolicies.Links = "url"
	if got := Process("[Guide](https://example.org/docs)", options); got != "example.org slash docs" {
		t.Fatalf("Markdown URL was rendered as %q", got)
	}
	options.Symbols = false
	if got := Process("https://example.org/docs", options); got != "https://example.org/docs" {
		t.Fatalf("disabled symbols changed the URL to %q", got)
	}
}

func TestSpeakAmbiguousSlashesKeepsNumericReadings(t *testing.T) {
	input := "example/docs, A/B, docs/123, and café/menu. 8/2, 9 / 3, 3.5/2, 24/7, 2026/12/09."
	want := "example slash docs, A slash B, docs slash 123, and café slash menu. " +
		"8 divided by 2, 9 divided by 3, 3.5 divided by 2, 24/7, 2026/12/09."
	if got := Process(input, Options{Symbols: true, SpeakAmbiguousSlashes: true}); got != want {
		t.Fatalf("got %q, want %q", got, want)
	}
	if got := Process(input, Options{SpeakAmbiguousSlashes: true}); got != input {
		t.Fatalf("disabled symbols changed input: %q", got)
	}
}

func TestSymbolReplacementsUseLongestMatchAndKeepSlashContext(t *testing.T) {
	options := Options{
		Symbols: true, OmitURLScheme: true, SpeakAmbiguousSlashes: true,
		SymbolReplacements: map[string]string{
			"→": "to", "!=": "does not equal", "=": "equals", "C++": "C plus plus",
			"+": "plus", "/": "forward slash", "8/2": "eight slash two", "←": "→",
		},
		PreserveTags: []string{"[A!=B]"},
	}
	input := "A!=B. C++ → C. D+E=F. 8/2 and example/docs. https://example.org/docs?a=8/2 [A!=B] ←"
	want := "A does not equal B. C plus plus to C. D plus E equals F. 8 divided by 2 and example forward slash docs. " +
		"example.org forward slash docs?a=8 forward slash 2 [A!=B] →"
	if got := Process(input, options); got != want {
		t.Fatalf("got %q, want %q", got, want)
	}
	if got := Process("ObjectiveC++.", Options{Symbols: true, SymbolReplacements: map[string]string{"C++": "C plus plus"}}); got != "ObjectiveC++." {
		t.Fatalf("replacement matched inside a word: %q", got)
	}
	options.Symbols = false
	if got := Process("A!=B.", options); got != "A!=B." {
		t.Fatalf("disabled symbols changed input: %q", got)
	}
}

func TestConfiguredTextSymbolWithEmojiRemovalAndNFC(t *testing.T) {
	options := Options{
		Symbols: true, RemoveEmoji: true, NormalizeUnicode: true,
		SymbolReplacements: map[string]string{"✔": "check mark", "Ω": "ohm"},
	}
	if got := Process("✔ ✔️ Ω.", options); got != "check mark ohm." {
		t.Fatalf("got %q, want %q", got, "check mark ohm.")
	}
}
