package wire

import (
	"github.com/char2cs/crowbar/extensions/git/internal/cli"
)

type Runner interface {
	Run(req cli.Request) (result cli.Result, err error)
}
