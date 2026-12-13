package gothic

import (
	"mime"
	"strings"
)

// DefaultMaxBodyBytes is the body limit hosts apply to procedure calls.
const DefaultMaxBodyBytes int64 = 1 << 20

// IsFormContentType reports whether value is a url-encoded form.
func IsFormContentType(value string) bool {
	if value == "" {
		return false
	}
	mediaType, _, err := mime.ParseMediaType(value)
	if err != nil {
		return false
	}
	return mediaType == "application/x-www-form-urlencoded"
}

// IsJSONContentType reports whether value is application/json or a structured
// JSON suffix such as application/problem+json.
func IsJSONContentType(value string) bool {
	if value == "" {
		return false
	}
	mediaType, _, err := mime.ParseMediaType(value)
	if err != nil {
		return false
	}
	return mediaType == "application/json" || strings.HasSuffix(mediaType, "+json")
}
