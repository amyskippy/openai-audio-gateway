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
