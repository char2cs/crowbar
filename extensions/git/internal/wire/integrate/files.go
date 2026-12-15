package integrate

import "github.com/char2cs/crowbar/extensions/git/internal/cli"

type Files interface {
	Stat(path string) (
		entry cli.Entry,
		err error,
	)
}
