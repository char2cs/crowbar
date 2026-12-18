package mapexpr

import (
	"strings"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/mapping/internal/mapwalk"

	"github.com/char2cs/crowbar/api/internal/engine/agent/descriptor"
)

const KeySeparator = "/"

func joined(
	branch descriptor.ExprAlternative,
	doc map[string]any,
) (
	any,
	bool,
) {
	parts := make([]string, 0, len(branch.Parts()))
	for _, path := range branch.Parts() {
		value, _ := mapwalk.Walk(doc, path)
		if text, ok := mapwalk.ScalarOf(value); ok && text != "" {
			parts = append(parts, text)
		}
	}
	if len(parts) == 0 {
		return nil, false
	}
	return strings.Join(parts, KeySeparator), true
}
