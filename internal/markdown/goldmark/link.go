package goldmark

import (
	"net/url"
	"strings"

	"github.com/yuin/goldmark/v2/text"
)

func destinationValue(value string) text.SingleLineValue {
	return text.NewSingleLineValueFromString(value, text.IdentityDecoder)
}

func resolveDestination(value string, image bool, resolve func(destination string, image bool) string) string {
	if resolve != nil {
		value = resolve(value, image)
	}
	if !safeURL(value, image) {
		if image {
			return ""
		}
		return "#"
	}
	return value
}

func safeURL(value string, image bool) bool {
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
