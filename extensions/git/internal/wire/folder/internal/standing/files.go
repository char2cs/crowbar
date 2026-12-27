package standing

import (
	"github.com/char2cs/crowbar/extensions/git/internal/cli/port"
)

type Files interface {
	Stat(path string) (
		entry port.Entry,
		err error,
	)
	ReadFile(path string) (
		content []byte,
		err error,
	)
}
