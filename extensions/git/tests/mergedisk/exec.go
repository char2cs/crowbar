package mergedisk

import (
	"os"

	"github.com/char2cs/crowbar/extensions/git/internal/cli"
	"github.com/char2cs/crowbar/extensions/git/internal/cli/file"
	"github.com/char2cs/crowbar/extensions/git/internal/fake/process"
)

const gitTemplate = "git"

type diskFiles func(path string) (
	entry file.Entry,
	err error,
)

type execGit struct {
	exec *process.Exec
}

func (f diskFiles) Stat(path string) (
	entry file.Entry,
	err error,
) {
	return f(path)
}

func (g execGit) Run(
	dir string,
	args ...string,
) (
	result cli.Result,
	err error,
) {
	child, err := g.exec.Run(process.Command{Template: gitTemplate, Args: args, Cwd: dir})
	if err != nil {
		return cli.Result{}, err
	}
	stdout, stderr := child.Output()
	exit, err := child.Wait()
	return cli.Result{Stdout: string(stdout), Stderr: string(stderr), ExitCode: int(exit)}, err
}

func osStat(path string) (
	entry file.Entry,
	err error,
) {
	_, err = os.Stat(path)
	return file.Entry{}, err
}
