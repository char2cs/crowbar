package scope

import (
	"github.com/char2cs/crowbar/api/internal/domain/folder/tree"
	domainoperation "github.com/char2cs/crowbar/api/internal/domain/operation"
)

func Inside(
	layout tree.Tree,
	root domainoperation.Operation,
	candidate domainoperation.Operation,
) bool {
	if candidate.Space != root.Space {
		return false
	}
	if root.Folder == "" {
		return true
	}
	held, found := layout.Folder(candidate.Folder)
	return found && Within(layout, held, root.Folder)
}
