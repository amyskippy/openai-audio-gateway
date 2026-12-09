package textproc

import (
	"strings"
	"unicode"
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

func renderMarkdown(input string, tags map[string]struct{}, options Options, filterEmoji func(string) string) string {
	policies := options.MarkdownPolicies
	ctx := parser.NewContext()
	ctx.Set(speechTagsKey, tags)
	source := []byte(input)
	doc := markdown.Parser().Parse(text.NewReader(source), parser.WithContext(ctx))
	var output strings.Builder
	listDepth := 0
	renderText := func(node ast.Node) string {
		return renderInline(node, source, policies, filterEmoji, false)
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
			listSentence := listDepth > 0 && policies.Lists != "preserve"
			addFullStops := options.MarkdownAddFullStops && (listDepth == 0 || listSentence)
			spoken := renderInline(node, source, policies, filterEmoji, addFullStops)
			if listSentence && !addFullStops {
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
	ending := strings.TrimRightFunc(spoken, func(r rune) bool {
		return unicode.IsSpace(r) || strings.ContainsRune("\"'”’»)]}", r)
	})
	last, _ := utf8.DecodeLastRuneInString(ending)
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

func renderInline(block ast.Node, source []byte, policies MarkdownPolicies, filterEmoji func(string) string, addFullStops bool) string {
	var line, output strings.Builder
	finishLine := func() {
		// Filter before adding punctuation so an omitted line stays empty.
		spoken := strings.TrimSpace(filterEmoji(line.String()))
		line.Reset()
		if spoken == "" {
			return
		}
		if output.Len() != 0 {
			output.WriteByte(' ')
		}
		output.WriteString(endSentence(spoken))
	}
	hardBreak := func() {
		if addFullStops {
			finishLine()
		} else {
			line.WriteByte(' ')
		}
	}
	_ = ast.Walk(block, func(node ast.Node, entering bool) (ast.WalkStatus, error) {
		if !entering {
			return ast.WalkContinue, nil
		}
		switch n := node.(type) {
		case *ast.Text:
			value := n.Segment.Value(source)
			if n.IsRaw() {
				line.Write(value)
			} else {
				line.Write(decodeText(value))
			}
			if n.HardLineBreak() {
				hardBreak()
			} else if n.SoftLineBreak() {
				line.WriteByte(' ')
			}
		case *ast.String:
			if n.IsRaw() || n.IsCode() {
				line.Write(n.Value)
			} else {
				line.Write(decodeText(n.Value))
			}
		case *ast.Emphasis:
			if policies.Emphasis == "omit" {
				return ast.WalkSkipChildren, nil
			}
		case *ast.Link:
			switch policies.Links {
			case "url":
				line.Write(decodeText(n.Destination))
				return ast.WalkSkipChildren, nil
			case "omit":
				return ast.WalkSkipChildren, nil
			}
		case *ast.AutoLink:
			switch policies.Links {
			case "url":
				line.Write(n.URL(source))
			case "omit":
			default:
				line.Write(n.Label(source))
			}
		case *ast.Image:
			if policies.Images == "omit" {
				return ast.WalkSkipChildren, nil
			}
		case *ast.CodeSpan:
			if policies.InlineCode == "omit" {
				return ast.WalkSkipChildren, nil
			}
			var code strings.Builder
			destination := &line
			if policies.InlineCode == "verbalize" {
				destination = &code
			}
			for c := n.FirstChild(); c != nil; c = c.NextSibling() {
				value := c.(*ast.Text).Value(source)
				chunk, split := strings.CutSuffix(string(value), "\n")
				destination.WriteString(chunk)
				if split {
					destination.WriteByte(' ')
				}
			}
			if policies.InlineCode == "verbalize" {
				line.WriteString(speakSymbols(code.String(), inlineCodeSymbolRules, "slash"))
			}
			return ast.WalkSkipChildren, nil
		case *ast.RawHTML:
			if tag := strings.ToLower(string(n.Segments.Value(source))); tag == "<br>" || tag == "<br/>" || tag == "<br />" {
				hardBreak()
			}
		case *extast.Strikethrough:
			if policies.Strikethrough != "preserve" {
				return ast.WalkSkipChildren, nil
			}
		}
		return ast.WalkContinue, nil
	})
	if !addFullStops {
		return strings.TrimSpace(filterEmoji(line.String()))
	}
	finishLine()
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
