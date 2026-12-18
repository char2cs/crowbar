package folder

import (
	"github.com/char2cs/crowbar/extensions/git/internal/cli/file"
)

type Stats interface {
	Stat(path string) (
		entry file.Entry,
		err error,
	)
}
