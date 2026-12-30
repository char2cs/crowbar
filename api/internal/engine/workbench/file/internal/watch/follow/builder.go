package follow

import "github.com/char2cs/crowbar/api/internal/engine/workbench/file/internal/watch/internal/subtree"

type Builder func(
	root string,
	anchor subtree.Anchor,
) (
	Tree,
	error,
)
