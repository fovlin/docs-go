// Package goldmark renders Markdown with goldmark and the docs-go dialect.
package goldmark

import (
	"bytes"
	"strings"

	md "acovia.net/docs-go/internal/markdown"
	"github.com/yuin/goldmark/v2/ast"
	"github.com/yuin/goldmark/v2/extension"
	"github.com/yuin/goldmark/v2/parser"
	"github.com/yuin/goldmark/v2/renderer/html"
	"github.com/yuin/goldmark/v2/text"
)

var documentParser = parser.New(
	parser.WithExtensions(extension.NewGFMParser(), containerParserExtension{}),
)

var documentRenderer = html.New(
	html.WithExtensions(extension.NewGFMHTMLRenderer(), containerRendererExtension{}),
	html.WithHardWraps(),
	html.WithUnsafe(),
)

// Document is the rendered page body and its metadata.
type Document struct {
	Body           string
	Headings       []md.Heading
	FirstH1        string
	FirstParagraph string
}

// Parse renders Markdown source to HTML and collects page metadata.
func Parse(source []byte, resolve func(destination string, image bool) string) *Document {
	normalized := strings.TrimPrefix(string(source), "\ufeff")
	normalized = strings.ReplaceAll(normalized, "\r\n", "\n")
	normalized = strings.ReplaceAll(normalized, "\r", "\n")
	source = []byte(normalized)

	root := documentParser.Parse(source)
	meta := &documentMeta{}
	prepare(root, source, resolve, meta)

	var output bytes.Buffer
	_ = documentRenderer.Render(&output, source, root)

	return &Document{
		Body:           output.String(),
		Headings:       meta.headings,
		FirstH1:        meta.firstH1,
		FirstParagraph: meta.firstParagraph,
	}
}

func prepare(root ast.Node, source []byte, resolve func(destination string, image bool) string, meta *documentMeta) {
	_ = ast.Walk(root, func(node ast.Node, entering bool) (ast.WalkStatus, error) {
		if !entering {
			return ast.WalkContinue, nil
		}

		switch n := node.(type) {
		case *ast.Heading:
			headingText := inlineText(n, source)
			id := meta.ids.Next(headingText)
			n.SetAttribute("id", text.NewMultiLineValueFromString(id, text.IdentityDecoder))
			meta.headings = append(meta.headings, md.Heading{Level: n.Level, Text: headingText, ID: id})
			if n.Level == 1 && meta.firstH1 == "" {
				meta.firstH1 = headingText
			}

		case *ast.Paragraph:
			if meta.firstParagraph == "" {
				if paragraph := inlineText(n, source); paragraph != "" {
					meta.firstParagraph = paragraph
				}
			}

		case *ast.Link:
			n.Destination = destinationValue(resolveDestination(n.Destination.Value(source), false, resolve))
		case *ast.Image:
			n.Destination = destinationValue(resolveDestination(n.Destination.Value(source), true, resolve))
		case *ast.AutoLink:
			if !md.SafeURL(n.Destination.Value(source), false) {
				n.Destination = destinationValue("#")
			}
		}
		return ast.WalkContinue, nil
	})
}
