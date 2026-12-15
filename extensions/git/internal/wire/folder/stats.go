package folder

import "github.com/char2cs/crowbar/extensions/git/internal/cli"

type Stats interface {
	Stat(path string) (
		entry cli.Entry,
		err error,
	)
}
