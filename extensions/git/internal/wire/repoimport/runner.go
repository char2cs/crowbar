package repoimport

import "github.com/char2cs/crowbar/extensions/git/internal/cli"

type Runner interface {
	Run(
		dir string,
		args ...string,
	) (
		result cli.Result,
		err error,
	)
}
