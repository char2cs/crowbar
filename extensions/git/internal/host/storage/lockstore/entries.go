package lockstore

import (
	scope "github.com/char2cs/crowbar/extensions/git/internal/lock/scope"
)

type Entries interface {
	Get(key string) (entry scope.Entry, found bool, err error)
	Set(key string, value []byte, ifRevision uint64) error
}
