package textproc

// MarkdownPolicies controls how individual Markdown elements are spoken.
// Empty values retain the default rendering behavior.
type MarkdownPolicies struct {
	Headings        string `yaml:"headings"`
	Emphasis        string `yaml:"emphasis"`
	Links           string `yaml:"links"`
	Images          string `yaml:"images"`
	CodeBlocks      string `yaml:"code_blocks"`
	InlineCode      string `yaml:"inline_code"`
	Tables          string `yaml:"tables"`
	Lists           string `yaml:"lists"`
	Blockquotes     string `yaml:"blockquotes"`
	Strikethrough   string `yaml:"strikethrough"`
	HorizontalRules string `yaml:"horizontal_rules"`
}
