package runner

import (
	"github.com/char2cs/crowbar/extensions/git/internal/cli"
)

type Runner interface {
	Run(
		dir string,
		args ...string,
	) (
		result cli.Result,
		err error,
	)
	Require(
		op string,
		dir string,
		args ...string,
	) error
	Exists(path string) bool
	GitDir(dir string) string
	Abort(dir string) error
}
