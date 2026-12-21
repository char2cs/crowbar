package fs

import "github.com/char2cs/crowbar/api/internal/engine/extension/internal/tree"

type Remover interface {
	Remove(scope tree.Scope, path string, depth tree.Depth) (err error)
}
