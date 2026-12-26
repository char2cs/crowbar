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
	Text(path string) (
		content string,
		err error,
	)
	Found(path string) (
		found bool,
		err error,
	)
}
