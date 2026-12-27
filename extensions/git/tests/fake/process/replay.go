package process

import (
	"errors"
	"io"

	"github.com/char2cs/crowbar/extensions/git/internal/cli"
	"github.com/char2cs/crowbar/extensions/git/internal/cli/output"
)

func Replay(
	out io.Writer,
	collected cli.Result,
	failure error,
) (
	result cli.Result,
	err error,
) {
	if failure != nil {
		return cli.Result{}, failure
	}
	_, err = out.Write([]byte(collected.Stdout))
	if errors.Is(err, output.ErrEnough) {
		return cli.Result{}, nil
	}
	collected.Stdout = ""
	return collected, err
}
