package mapping

import "strings"

const keySeparator = "/"

func Join(paths ...string) ExprAlternative {
	parts := make([]string, len(paths))
	for index, path := range paths {
		parts[index] = strings.TrimSpace(path)
	}
	return ExprAlternative{parts: parts}
}

func (b ExprAlternative) joined(doc map[string]any) (
	any,
	bool,
) {
	parts := make([]string, 0, len(b.parts))
	for _, path := range b.parts {
		value, _ := walk(doc, path)
		if text, ok := scalarOf(value); ok && text != "" {
			parts = append(parts, text)
		}
	}
	if len(parts) == 0 {
		return nil, false
	}
	return strings.Join(parts, keySeparator), true
}
