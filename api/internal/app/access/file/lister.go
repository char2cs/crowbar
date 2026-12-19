package file

import (
	workbench "github.com/char2cs/crowbar/api/internal/engine/workbench/file"
)

type Lister interface {
	Tree(
		root string,
		dir string,
	) (
		nodes []workbench.Node,
		err error,
	)
}
