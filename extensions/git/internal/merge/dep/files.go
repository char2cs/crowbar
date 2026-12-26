package dep

import (
	"github.com/char2cs/crowbar/extensions/git/internal/cli/port"
)

type Files interface {
	Stat(path string) (entry port.Entry, err error)
	Read(
		path string,
		offset uint64,
		length uint32,
	) (
		data []byte,
		err error,
	)
}
