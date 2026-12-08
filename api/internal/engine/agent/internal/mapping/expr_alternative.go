package mapping

import "github.com/char2cs/crowbar/api/internal/engine/agent/descriptor"

func read(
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
	return walk(doc, branch.Source())
}
