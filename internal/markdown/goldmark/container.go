package goldmark

import (
	"fmt"
	stdhtml "html"
	"io"
	"strings"

	"github.com/yuin/goldmark/v2/ast"
	"github.com/yuin/goldmark/v2/parser"
	"github.com/yuin/goldmark/v2/renderer"
	"github.com/yuin/goldmark/v2/renderer/html"
	"github.com/yuin/goldmark/v2/text"
	"github.com/yuin/goldmark/v2/util"
)

var kindContainer = ast.NewNodeKind("Container")

var containerTitles = map[string]string{
	"tip": "TIP", "info": "INFO", "note": "NOTE",
	"warning": "WARNING", "danger": "DANGER", "details": "Details",
}

type containerNode struct {
	ast.BaseBlock
	kind  string
	title string
}

func newContainerNode(kind, title string) *containerNode {
	n := &containerNode{kind: kind, title: title}
	n.Init(n)
	return n
}

func (n *containerNode) Kind() ast.NodeKind {
	return kindContainer
}

func (n *containerNode) Dump(_ []byte) *ast.NodeDump {
	return ast.NewNodeDump(n, nil)
}

type containerParser struct{}

func (containerParser) Trigger() []byte {
	return []byte{':'}
}

func (containerParser) Open(parent ast.Node, reader text.Reader, pc parser.Context) (ast.Node, parser.State) {
	line, _ := reader.PeekLine()
	kind, title, ok := containerStart(line, reader.LineOffset())
	if !ok {
		return nil, parser.NoChildren
	}

	reader.AdvanceToEOL()
	return newContainerNode(kind, title), parser.HasChildren
}

func (containerParser) Continue(node ast.Node, reader text.Reader, pc parser.Context) parser.State {
	line, _ := reader.PeekLine()
	if !isContainerClose(line, reader.LineOffset()) {
		return parser.Continue | parser.HasChildren
	}

	blocks := pc.OpenedBlocks()
	indent, _ := util.IndentWidth(line, reader.LineOffset())
	listIndent := 0
	for index := len(blocks) - 1; index >= 0; index-- {
		current := blocks[index].Node
		if current == node {
			break
		}
		switch current := current.(type) {
		case *ast.CodeBlock:
			if current.CodeBlockKind == ast.CodeBlockKindFenced {
				return parser.Continue | parser.HasChildren
			}
		case *ast.HTMLBlock, *containerNode:
			return parser.Continue | parser.HasChildren
		case *ast.ListItem:
			listIndent += current.Offset()
		}
	}
	if listIndent > 0 && indent >= listIndent {
		return parser.Continue | parser.HasChildren
	}

	reader.AdvanceToEOL()
	return parser.Close
}

func (containerParser) Close(node ast.Node, reader text.Reader, pc parser.Context) {}

func (containerParser) CanInterruptParagraph() bool {
	return true
}

func (containerParser) CanAcceptIndentedLine() bool {
	return false
}

func containerStart(line []byte, offset int) (kind, title string, ok bool) {
	indent, pos := util.IndentWidth(line, offset)
	if indent > 3 || !strings.HasPrefix(string(line[pos:]), ":::") {
		return "", "", false
	}

	rest := strings.TrimSpace(string(line[pos+3:]))
	fields := strings.Fields(rest)
	if len(fields) == 0 {
		return "", "", false
	}

	kind = strings.ToLower(fields[0])
	title, ok = containerTitles[kind]
	if !ok {
		return "", "", false
	}
	if custom := strings.TrimSpace(rest[len(fields[0]):]); custom != "" {
		title = custom
	}
	return kind, title, true
}

func isContainerClose(line []byte, offset int) bool {
	indent, pos := util.IndentWidth(line, offset)
	return indent <= 3 && strings.TrimSpace(string(line[pos:])) == ":::"
}

func renderContainer(writer io.Writer, source []byte, node ast.Node, entering bool, rc renderer.Context) (ast.WalkStatus, error) {
	n := node.(*containerNode)
	w := writer.(util.BufWriter)
	tag, titleTag := "div", "p"
	if n.kind == "details" {
		tag, titleTag = "details", "summary"
	}

	if entering {
		fmt.Fprintf(w, `<%s class="custom-block %s">`+"\n", tag, stdhtml.EscapeString(n.kind))
		fmt.Fprintf(w, `<%s class="custom-block-title">%s</%s>`+"\n", titleTag, stdhtml.EscapeString(n.title), titleTag)
	} else {
		fmt.Fprintf(w, "</%s>\n", tag)
	}
	return ast.WalkContinue, nil
}

type containerParserExtension struct{}

func (containerParserExtension) ParserOptions(*parser.Config) []parser.Option {
	return []parser.Option{
		parser.WithBlockParsers(util.Prioritized[parser.BlockParser](containerParser{}, 500)),
	}
}

type containerRendererExtension struct{}

func (containerRendererExtension) RendererOptions(*html.Config) []html.Option {
	return []html.Option{
		html.WithNodeRenderer(kindContainer, html.NodeRendererFunc(renderContainer)),
	}
}
