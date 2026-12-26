package fs

import "github.com/char2cs/crowbar/api/internal/engine/extension/internal/tree"

type Reader interface {
	Read(scope tree.Scope, path string, offset, length int64) (data []byte, err error)
	List(scope tree.Scope, path string) (entries []tree.Entry, err error)
	Stat(scope tree.Scope, path string) (entry tree.Entry, err error)
}
