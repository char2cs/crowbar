package gitport

import (
	"io"

	"github.com/char2cs/crowbar/extensions/git/internal/cli"
	"github.com/char2cs/crowbar/extensions/git/tests/fake/process"
)

const gitTemplate = "git"

type Git struct {
	Exec *process.Exec
}

func (g Git) Run(
	dir string,
	args ...string,
) (
	result cli.Result,
	err error,
) {
	return g.Feed(dir, nil, args...)
}

func (g Git) Stream(
	dir string,
	out io.Writer,
	args ...string,
) (
	result cli.Result,
	err error,
) {
	result, err = g.Run(dir, args...)
	return Replay(out, result, err)
}

func (g Git) Feed(
	dir string,
	input []byte,
	args ...string,
) (
	result cli.Result,
	err error,
) {
	child, err := g.Exec.Run(process.Command{Template: gitTemplate, Args: args, Cwd: dir, Stdin: input})
	if err != nil {
		return cli.Result{}, err
	}
	stdout, stderr := child.Output()
	exit, err := child.Wait()
	return cli.Result{Stdout: string(stdout), Stderr: string(stderr), ExitCode: int(exit)}, err
}
