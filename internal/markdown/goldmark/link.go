package goldmark

import (
	md "acovia.net/docs-go/internal/markdown"
	"github.com/yuin/goldmark/v2/text"
)

func destinationValue(value string) text.SingleLineValue {
	return text.NewSingleLineValueFromString(value, text.IdentityDecoder)
}

func resolveDestination(value string, image bool, resolve func(destination string, image bool) string) string {
	if resolve != nil {
		value = resolve(value, image)
	}
	if !md.SafeURL(value, image) {
		if image {
			return ""
		}
		return "#"
	}
	return value
}
