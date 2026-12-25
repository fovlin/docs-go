package markdown

import (
	"net/url"
	"strconv"
	"strings"
	"unicode"
)

// Heading is one heading in a document, in source order.
type Heading struct {
	Level int
	Text  string
	ID    string
}

// HeadingIDs allocates unique heading IDs in source order.
type HeadingIDs struct {
	used map[string]bool
}

// Next returns the next unique ID for text.
func (ids *HeadingIDs) Next(text string) string {
	base := SlugifyHeading(text)
	if base == "" {
		base = "section"
	}
	if ids.used == nil {
		ids.used = make(map[string]bool)
	}

	id := base
	for count := 1; ids.used[id]; count++ {
		id = base + "-" + strconv.Itoa(count)
	}
	ids.used[id] = true
	return id
}

// SlugifyHeading converts heading text into an anchor slug.
func SlugifyHeading(value string) string {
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

// SafeURL reports whether a link or image destination may be rendered.
func SafeURL(value string, image bool) bool {
	parsed, err := url.Parse(strings.TrimSpace(value))
	if err != nil {
		return false
	}

	switch strings.ToLower(parsed.Scheme) {
	case "", "http", "https":
		return true
	case "mailto":
		return !image
	}

	return false
}

var containerTitles = map[string]string{
	"tip": "TIP", "info": "INFO", "note": "NOTE",
	"warning": "WARNING", "danger": "DANGER", "details": "Details",
}

// ContainerHeading parses the text after a ":::" container opener.
func ContainerHeading(rest string) (kind, title string, ok bool) {
	rest = strings.TrimSpace(rest)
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
