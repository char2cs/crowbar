package integrate

import (
	"github.com/char2cs/crowbar/extensions/git/internal/cli/file"
)

type Files interface {
	Stat(path string) (
		entry file.Entry,
		err error,
	)
}
