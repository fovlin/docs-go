package goldmark

import (
	"strings"

	md "acovia.net/docs-go/internal/markdown"
	"github.com/yuin/goldmark/v2/ast"
)

type documentMeta struct {
	ids            md.HeadingIDs
	headings       []md.Heading
	firstH1        string
	firstParagraph string
}

func inlineText(node ast.Node, source []byte) string {
	var builder strings.Builder

	var walk func(ast.Node)
	walk = func(parent ast.Node) {
		for child := parent.FirstChild(); child != nil; child = child.NextSibling() {
			switch n := child.(type) {
			case *ast.Text:
				builder.WriteString(n.Value.Value(source))
				if n.SoftLineBreak() || n.HardLineBreak() {
					builder.WriteByte(' ')
				}
			case *ast.CodeSpan:
				builder.WriteString(n.Value.Value(source))
			case *ast.AutoLink:
				builder.WriteString(n.Label.Value(source))
			case *ast.RawHTML:
			default:
				walk(child)
			}
		}
	}
	walk(node)

	return strings.Join(strings.Fields(builder.String()), " ")
}
