package model

import (
	"regexp"
	"strconv"
	"strings"
)

func extractJSONStringFieldLoose(body []byte, key string) string {
	values := extractJSONStringFieldsLoose(body, key)
	if len(values) == 0 {
		return ""
	}
	return strings.TrimSpace(values[0])
}

func extractJSONStringFieldsLoose(body []byte, key string) []string {
	key = strings.TrimSpace(key)
	if key == "" {
		return nil
	}
	pattern := `"` + regexp.QuoteMeta(key) + `"\s*:\s*"((?:\\.|[^"\\])*)"`
	re := regexp.MustCompile(pattern)
	matches := re.FindAllSubmatch(body, -1)
	out := make([]string, 0, len(matches))
	for _, m := range matches {
		if len(m) < 2 {
			continue
		}
		raw := string(m[1])
		decoded, err := strconv.Unquote(`"` + raw + `"`)
		if err != nil {
			continue
		}
		decoded = strings.TrimSpace(decoded)
		if decoded == "" {
			continue
		}
		out = append(out, decoded)
	}
	return out
}
