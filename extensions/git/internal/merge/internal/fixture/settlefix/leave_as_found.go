package settlefix

import (
	"github.com/char2cs/crowbar/extensions/git/internal/cli"
)

func Boom() cli.Result {
	return cli.Result{ExitCode: 1, Stderr: "fatal: boom"}
}

func CannotAbort() cli.Result {
	return cli.Result{ExitCode: 128, Stderr: "cannot abort"}
}
