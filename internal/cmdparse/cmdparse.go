package cmdparse

import (
	"fmt"
	"strings"
	"unicode"
)

// ParseWords parses a shell-like command line into argv words without executing shell expansions.
func ParseWords(input string) ([]string, error) {
	input = strings.TrimSpace(input)
	if input == "" {
		return nil, nil
	}

	var (
		args    []string
		current strings.Builder
		quote   rune
		escaped bool
	)

	flush := func() {
		if current.Len() == 0 {
			return
		}
		args = append(args, current.String())
		current.Reset()
	}

	for _, r := range input {
		if escaped {
			current.WriteRune(r)
			escaped = false
			continue
		}
		if r == '\\' {
			escaped = true
			continue
		}
		if quote != 0 {
			if r == quote {
				quote = 0
				continue
			}
			current.WriteRune(r)
			continue
		}

		switch {
		case r == '"' || r == '\'':
			quote = r
		case unicode.IsSpace(r):
			flush()
		default:
			current.WriteRune(r)
		}
	}

	if escaped {
		return nil, fmt.Errorf("trailing escape character")
	}
	if quote != 0 {
		return nil, fmt.Errorf("unclosed quote")
	}
	flush()
	return args, nil
}

// HasShellOperators returns true when argv includes common shell control/operator tokens.
func HasShellOperators(args []string) bool {
	for _, arg := range args {
		trimmed := strings.TrimSpace(arg)
		switch trimmed {
		case "&&", "||", ";", "|", ">", ">>", "<", "<<", "&":
			return true
		}
		if strings.Contains(trimmed, "$(") || strings.Contains(trimmed, "`") {
			return true
		}
	}
	return false
}
