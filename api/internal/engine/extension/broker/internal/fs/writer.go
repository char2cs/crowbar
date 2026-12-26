package fs

import "github.com/char2cs/crowbar/api/internal/engine/extension/internal/tree"

type Writer interface {
	Write(scope tree.Scope, path string, data []byte) (err error)
	Mkdir(scope tree.Scope, path string) (err error)
	Rename(scope tree.Scope, from, to string) (err error)
}
