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

func renderMarkdown(input string, tags map[string]struct{}, policies MarkdownPolicies, filterEmoji func(string) string) string {
	ctx := parser.NewContext()
	ctx.Set(speechTagsKey, tags)
	source := []byte(input)
	doc := markdown.Parser().Parse(text.NewReader(source), parser.WithContext(ctx))
	var output strings.Builder
	listDepth := 0
	renderText := func(node ast.Node) string {
		// Filter before adding synthetic punctuation or table labels.
		return strings.TrimSpace(filterEmoji(renderInline(node, source, policies)))
	}
	const paragraphBreak = "\n\n"
	separator := paragraphBreak
	writeBlock := func(spoken string) {
		if strings.TrimSpace(spoken) == "" {
			return
		}
		if output.Len() != 0 {
			output.WriteString(separator)
		}
		output.WriteString(spoken)
		separator = paragraphBreak
	}
	_ = ast.Walk(doc, func(node ast.Node, entering bool) (ast.WalkStatus, error) {
		if !entering {
			if node.Kind() == ast.KindListItem {
				listDepth--
			}
			return ast.WalkContinue, nil
		}
		switch node.Kind() {
		case ast.KindHTMLBlock:
			return ast.WalkSkipChildren, nil
		case ast.KindCodeBlock, ast.KindFencedCodeBlock:
			if policies.CodeBlocks == "preserve" {
				writeBlock(strings.TrimRight(filterEmoji(string(node.Lines().Value(source))), "\r\n"))
			}
			return ast.WalkSkipChildren, nil
		case extast.KindTable:
			if policies.Tables == "narrate" {
				writeBlock(narrateTable(node, renderText))
			}
			return ast.WalkSkipChildren, nil
		case ast.KindThematicBreak:
			separator = paragraphBreak
			if policies.HorizontalRules == "omit" {
				separator = " "
			}
			return ast.WalkSkipChildren, nil
		case ast.KindBlockquote:
			if policies.Blockquotes == "omit" {
				return ast.WalkSkipChildren, nil
			}
		case ast.KindList:
			if policies.Lists == "omit" {
				return ast.WalkSkipChildren, nil
			}
		case ast.KindListItem:
			listDepth++
		case ast.KindHeading:
			if policies.Headings != "omit" {
				spoken := renderText(node)
				if policies.Headings != "preserve" {
					spoken = endSentence(spoken)
				}
				writeBlock(spoken)
			}
			return ast.WalkSkipChildren, nil
		case ast.KindParagraph, ast.KindTextBlock:
			spoken := renderText(node)
			if listDepth > 0 && policies.Lists != "preserve" {
				spoken = endSentence(spoken)
			}
			writeBlock(spoken)
			return ast.WalkSkipChildren, nil
		}
		return ast.WalkContinue, nil
	})
	return output.String()
}

func endSentence(spoken string) string {
	last, _ := utf8.DecodeLastRuneInString(strings.TrimRight(spoken, "\"'”’»)]}"))
	if spoken != "" && !strings.ContainsRune(".!?…。！？", last) {
		return spoken + "."
	}
	return spoken
}

func narrateTable(table ast.Node, renderText func(ast.Node) string) string {
	header := table.FirstChild()
	if header == nil {
		return ""
	}
	var headings []string
	for cell := header.FirstChild(); cell != nil; cell = cell.NextSibling() {
		headings = append(headings, renderText(cell))
	}
	if header.NextSibling() == nil {
		var spoken []string
		for _, heading := range headings {
			if heading != "" {
				spoken = append(spoken, endSentence(heading))
			}
		}
		return strings.Join(spoken, " ")
	}
	var rows []string
	for row := header.NextSibling(); row != nil; row = row.NextSibling() {
		var values []string
		column := 0
		for cell := row.FirstChild(); cell != nil; cell = cell.NextSibling() {
			value := renderText(cell)
			if value != "" {
				if column < len(headings) && headings[column] != "" {
					value = headings[column] + ": " + value
				}
				values = append(values, endSentence(value))
			}
			column++
		}
		if len(values) != 0 {
			rows = append(rows, strings.Join(values, " "))
		}
	}
	return strings.Join(rows, "\n\n")
}

func renderInline(block ast.Node, source []byte, policies MarkdownPolicies) string {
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
		case *ast.Emphasis:
			if policies.Emphasis == "omit" {
				return ast.WalkSkipChildren, nil
			}
		case *ast.Link:
			switch policies.Links {
			case "url":
				output.Write(decodeText(n.Destination))
				return ast.WalkSkipChildren, nil
			case "omit":
				return ast.WalkSkipChildren, nil
			}
		case *ast.AutoLink:
			switch policies.Links {
			case "url":
				output.Write(n.URL(source))
			case "omit":
			default:
				output.Write(n.Label(source))
			}
		case *ast.Image:
			if policies.Images == "omit" {
				return ast.WalkSkipChildren, nil
			}
		case *ast.CodeSpan:
			if policies.InlineCode == "omit" {
				return ast.WalkSkipChildren, nil
			}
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
			if policies.Strikethrough != "preserve" {
				return ast.WalkSkipChildren, nil
			}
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
