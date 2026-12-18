package side

import (
	"os"
	"strings"

	"github.com/char2cs/crowbar/extensions/git/internal/cli"
	"github.com/char2cs/crowbar/extensions/git/internal/fake"
	"github.com/char2cs/crowbar/extensions/git/internal/fake/process"
)

const gitTemplate = "git"

type ExecGit struct {
	exec  *process.Exec
	calls []string
}

func NewExecGit(repo *fake.Repo) *ExecGit {
	return &ExecGit{exec: repo.Process()}
}

func (g *ExecGit) Run(
	dir string,
	args ...string,
) (
	out cli.Result,
	err error,
) {
	g.calls = append(g.calls, strings.Join(args, " "))
	child, err := g.exec.Run(process.Command{Template: gitTemplate, Args: args, Cwd: dir})
	if err != nil {
		return cli.Result{}, err
	}
	stdout, stderr := child.Output()
	exit, err := child.Wait()
	return cli.Result{Stdout: string(stdout), Stderr: string(stderr), ExitCode: int(exit)}, err
}

func (g *ExecGit) Calls() []string {
	return g.calls
}

type DiskFiles struct {
	reads int
}

func (f *DiskFiles) Read(
	path string,
	offset uint64,
	length uint32,
) (
	data []byte,
	err error,
) {
	f.reads++
	whole, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}
	start := min(offset, uint64(len(whole)))
	return whole[start:min(start+uint64(length), uint64(len(whole)))], nil
}

func (f *DiskFiles) Reads() int {
	return f.reads
}
