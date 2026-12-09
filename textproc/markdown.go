package textproc

import (
	"strings"
	"unicode/utf8"

	"github.com/yuin/goldmark"
	"github.com/yuin/goldmark/ast"
	"github.com/yuin/goldmark/extension"
	extast "github.com/yuin/goldmark/extension/ast"
	"github.com/yuin/goldmark/parser"
	"github.com/yuin/goldmark/text"
	"github.com/yuin/goldmark/util"
)

var speechTagsKey = parser.NewContextKey()

var markdown = goldmark.New(
	goldmark.WithExtensions(extension.GFM),
	goldmark.WithParserOptions(parser.WithInlineParsers(util.Prioritized(speechTagParser{}, 150))),
)

func renderMarkdown(input string, tags map[string]struct{}) string {
	ctx := parser.NewContext()
	ctx.Set(speechTagsKey, tags)
	source := []byte(input)
	doc := markdown.Parser().Parse(text.NewReader(source), parser.WithContext(ctx))
	var output strings.Builder
	listDepth := 0
	_ = ast.Walk(doc, func(node ast.Node, entering bool) (ast.WalkStatus, error) {
		switch node.Kind() {
		case ast.KindCodeBlock, ast.KindFencedCodeBlock, ast.KindHTMLBlock, extast.KindTable, ast.KindThematicBreak:
			// A paragraph break already gives surrounding text a pause.
			return ast.WalkSkipChildren, nil
		case ast.KindListItem:
			if entering {
				listDepth++
			} else {
				listDepth--
			}
		case ast.KindParagraph, ast.KindHeading, ast.KindTextBlock:
			if !entering {
				break
			}
			spoken := strings.TrimSpace(renderInline(node, source))
			if spoken != "" {
				if output.Len() != 0 {
					output.WriteString("\n\n")
				}
				output.WriteString(spoken)
				if listDepth > 0 || node.Kind() == ast.KindHeading {
					last, _ := utf8.DecodeLastRuneInString(strings.TrimRight(spoken, "\"'”’»)]}"))
					if !strings.ContainsRune(".!?…。！？", last) {
						output.WriteByte('.')
					}
				}
			}
			return ast.WalkSkipChildren, nil
		}
		return ast.WalkContinue, nil
	})
	return output.String()
}

func renderInline(block ast.Node, source []byte) string {
	var output strings.Builder
	_ = ast.Walk(block, func(node ast.Node, entering bool) (ast.WalkStatus, error) {
		if !entering {
			return ast.WalkContinue, nil
		}
		switch n := node.(type) {
		case *ast.Text:
			value := n.Segment.Value(source)
			if n.IsRaw() {
				output.Write(value)
			} else {
				output.Write(decodeText(value))
			}
			if n.SoftLineBreak() || n.HardLineBreak() {
				output.WriteByte(' ')
			}
		case *ast.String:
			if n.IsRaw() || n.IsCode() {
				output.Write(n.Value)
			} else {
				output.Write(decodeText(n.Value))
			}
		case *ast.AutoLink:
			output.Write(n.Label(source))
		case *ast.CodeSpan:
			for c := n.FirstChild(); c != nil; c = c.NextSibling() {
				value := c.(*ast.Text).Value(source)
				line, split := strings.CutSuffix(string(value), "\n")
				output.WriteString(line)
				if split {
					output.WriteByte(' ')
				}
			}
			return ast.WalkSkipChildren, nil
		case *ast.RawHTML:
			if tag := strings.ToLower(string(n.Segments.Value(source))); tag == "<br>" || tag == "<br/>" || tag == "<br />" {
				output.WriteByte(' ')
			}
		case *extast.Strikethrough:
			return ast.WalkSkipChildren, nil
		}
		return ast.WalkContinue, nil
	})
	return output.String()
}

// Decode references in one pass so escaped or already decoded ampersands
// never introduce a second entity.
func decodeText(value []byte) []byte {
	out := util.NewCopyOnWriteBuffer(value)
	start := 0
	for i := 0; i < len(value); i++ {
		switch value[i] {
		case '\\':
			if i+1 < len(value) && util.IsPunct(value[i+1]) {
				out.Write(value[start:i])
				i++
				start = i
			}
		case '&':
			end := i + 1
			if end < len(value) && value[end] == '#' {
				end++
			}
			for end < len(value) && util.IsAlphaNumeric(value[end]) {
				end++
			}
			if end >= len(value) || value[end] != ';' {
				continue
			}
			entity := value[i : end+1]
			decoded := util.ResolveNumericReferences(util.ResolveEntityNames(entity))
			if len(decoded) != len(entity) {
				out.Write(value[start:i])
				out.Write(decoded)
				start = end + 1
				i = end
			}
		}
	}
	if out.IsCopied() {
		out.Write(value[start:])
	}
	return out.Bytes()
}

// speechTagParser recognizes configured cues before the Markdown link parser.
type speechTagParser struct{}

func (p speechTagParser) Trigger() []byte { return []byte{'['} }

func (speechTagParser) Parse(_ ast.Node, block text.Reader, ctx parser.Context) ast.Node {
	tags, _ := ctx.Get(speechTagsKey).(map[string]struct{})
	if len(tags) == 0 {
		return nil
	}
	line, _ := block.PeekLine()
	if n := tagLength(util.BytesToReadOnlyString(line), tags); n != 0 {
		block.Advance(n)
		node := ast.NewString(line[:n])
		node.SetRaw(true)
		return node
	}
	return nil
}
