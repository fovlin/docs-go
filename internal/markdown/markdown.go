// Package markdown parses the Markdown subset used by docs-go.
//
// Parsing and rendering are separate: Parse builds a tree of blocks that hold
// their parsed content, and each block renders itself to HTML when
// Document.Render is called. Parsing is intentionally forgiving: unknown or
// malformed syntax degrades to text.
package markdown

import "strings"

// Document is the parsed form of one Markdown file. The block tree is kept
// private; callers use Render and the exported metadata fields.
type Document struct {
	blocks []block

	Headings       []Heading
	FirstH1        string
	FirstParagraph string
}

// block is one parsed block. Rendering writes into the renderer's builder.
type block interface {
	render(*renderer)
}

type parser struct {
	headingIDs     HeadingIDs
	headings       []Heading
	firstH1        string
	firstParagraph string
}

// Parse converts Markdown source into a document. It never returns an error:
// malformed constructs degrade to text, which is the useful behaviour for a
// documentation generator.
func Parse(source []byte) *Document {
	text := strings.TrimPrefix(string(source), "\ufeff")
	text = strings.ReplaceAll(text, "\r\n", "\n")
	text = strings.ReplaceAll(text, "\r", "\n")

	p := &parser{}
	blocks := p.parseBlocks(strings.Split(text, "\n"))

	return &Document{
		blocks:         blocks,
		Headings:       p.headings,
		FirstH1:        p.firstH1,
		FirstParagraph: p.firstParagraph,
	}
}
