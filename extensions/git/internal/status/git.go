package status

import (
	"github.com/char2cs/crowbar/extensions/git/internal/cli"
)

type Git interface {
	Run(
		dir string,
		args ...string,
	) (cli.Result, error)
	Feed(
		dir string,
		input []byte,
		args ...string,
	) (cli.Result, error)
}
