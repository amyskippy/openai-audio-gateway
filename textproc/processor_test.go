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
	got := Process(input, Options{
		Markdown:     true,
		Replacements: map[string]string{"VRAM": "V RAM", "C++": "C plus plus"},
	})
	if got != want {
		t.Fatalf("got %q, want %q", got, want)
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
