package mergedisk

import (
	"io/fs"
	"os"
	"path/filepath"

	"github.com/char2cs/crowbar/extensions/git/internal/cli"
	"github.com/char2cs/crowbar/extensions/git/internal/cli/port"
	"github.com/char2cs/crowbar/extensions/git/tests/fake/process"
)

const gitTemplate = "git"

type diskFiles func(path string) (
	entry port.Entry,
	err error,
)

type execGit struct {
	exec *process.Exec
}

func (f diskFiles) Stat(path string) (
	entry port.Entry,
	err error,
) {
	return f(path)
}

func (diskFiles) Read(
	path string,
	_ uint64,
	_ uint32,
) (
	data []byte,
	err error,
) {
	return fs.ReadFile(os.DirFS(filepath.Dir(path)), filepath.Base(path))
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
	entry port.Entry,
	err error,
) {
	_, err = os.Stat(path)
	return port.Entry{}, err
}
