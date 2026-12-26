package save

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
	Require(
		op string,
		dir string,
		args ...string,
	) error
}
