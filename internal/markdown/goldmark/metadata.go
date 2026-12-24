package goldmark

import (
	"strconv"
	"strings"
	"unicode"

	"github.com/yuin/goldmark/v2/ast"
)

type documentMeta struct {
	used           map[string]bool
	headings       []Heading
	firstH1        string
	firstParagraph string
}

func (m *documentMeta) headingID(text string) string {
	base := slugifyHeading(text)
	if base == "" {
		base = "section"
	}

	id := base
	for count := 1; m.used[id]; count++ {
		id = base + "-" + strconv.Itoa(count)
	}
	m.used[id] = true
	return id
}

func slugifyHeading(value string) string {
	value = strings.ToLower(strings.TrimSpace(value))

	var builder strings.Builder
	lastHyphen := false
	for _, char := range value {
		switch {
		case unicode.IsLetter(char) || unicode.IsDigit(char):
			builder.WriteRune(char)
			lastHyphen = false
		case char == ' ' || char == '-' || char == '_':
			if builder.Len() > 0 && !lastHyphen {
				builder.WriteByte('-')
				lastHyphen = true
			}
		}
	}

	return strings.Trim(builder.String(), "-")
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
