package changereview

import (
	"bytes"
	"encoding/json"
	"strings"
)

// ReviewJSONQuote marshals a value as compact JSON without HTML escaping.
func ReviewJSONQuote(value any) string {
	var buffer bytes.Buffer
	encoder := json.NewEncoder(&buffer)
	encoder.SetEscapeHTML(false)
	if err := encoder.Encode(value); err != nil {
		return "\"\""
	}
	return strings.TrimSuffix(buffer.String(), "\n")
}
