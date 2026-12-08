package mapping

import (
	"strings"

	"github.com/char2cs/crowbar/api/internal/engine/agent/descriptor"
)

const keySeparator = "/"

func joined(
	branch descriptor.ExprAlternative,
	doc map[string]any,
) (
	any,
	bool,
) {
	parts := make([]string, 0, len(branch.Parts()))
	for _, path := range branch.Parts() {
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
