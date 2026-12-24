package audit

import (
	"github.com/char2cs/crowbar/extensions/git/internal/cli"
)

type Session interface {
	Run(
		dir string,
		args ...string,
	) (
		result cli.Result,
		err error,
	)
	Found(path string) (
		found bool,
		err error,
	)
}
