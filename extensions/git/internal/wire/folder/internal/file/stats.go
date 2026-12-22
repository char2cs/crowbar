package file

import (
	"github.com/char2cs/crowbar/extensions/git/internal/cli/port"
)

type Stats interface {
	Stat(path string) (
		entry port.Entry,
		err error,
	)
}
