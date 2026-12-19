package mapexpr

import (
	"github.com/char2cs/crowbar/api/internal/engine/agent/descriptor"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/mapping/internal/mapwalk"
)

func Read(
	branch descriptor.ExprAlternative,
	doc map[string]any,
) (
	any,
	bool,
) {
	switch {
	case branch.Regexp() != nil:
		return capture(branch, doc)
	case branch.Parts() != nil:
		return joined(branch, doc)
	case branch.Inner() != "":
		return decoded(branch, doc)
	}
	return mapwalk.Walk(doc, branch.Source())
}
