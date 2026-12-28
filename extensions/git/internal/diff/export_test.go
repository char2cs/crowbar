package diff

import (
	"errors"
	"fmt"
	"io"
	"strings"

	"github.com/char2cs/crowbar/extensions/git/internal/cli"
	"github.com/char2cs/crowbar/extensions/git/internal/cli/output"
	"github.com/char2cs/crowbar/extensions/git/internal/diff/command"
	"github.com/char2cs/crowbar/extensions/git/tests/fake"
	"github.com/char2cs/crowbar/extensions/git/tests/fake/gitport"
	"github.com/char2cs/crowbar/extensions/git/tests/fake/process"
)

const gitTemplate = "git"

type ExecGit struct {
	exec *process.Exec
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
	child, err := g.exec.Run(process.Command{Template: gitTemplate, Args: args, Cwd: dir})
	if err != nil {
		return cli.Result{}, err
	}
	stdout, stderr := child.Output()
	exit, err := child.Wait()
	return cli.Result{Stdout: string(stdout), Stderr: string(stderr), ExitCode: int(exit)}, err
}

func (g *ExecGit) Stream(
	dir string,
	out io.Writer,
	args ...string,
) (
	result cli.Result,
	err error,
) {
	result, err = g.Run(dir, args...)
	return gitport.Replay(out, result, err)
}

type ScriptedGit struct {
	out     cli.Result
	failure error
	calls   []string
}

func NewFixedGit(out cli.Result) *ScriptedGit {
	return &ScriptedGit{out: out}
}

func NewBrokenGit(failure error) *ScriptedGit {
	return &ScriptedGit{failure: failure}
}

func (g *ScriptedGit) Run(
	_ string,
	args ...string,
) (
	out cli.Result,
	err error,
) {
	g.calls = append(g.calls, strings.Join(args, " "))
	return g.out, g.failure
}

func (g *ScriptedGit) Stream(
	dir string,
	out io.Writer,
	args ...string,
) (
	result cli.Result,
	err error,
) {
	result, err = g.Run(dir, args...)
	return gitport.Replay(out, result, err)
}

func (g *ScriptedGit) Calls() []string {
	return g.calls
}

const (
	LargeFiles  = 10_000
	largeChunks = 100
	LargePath   = "packages/generated.json"
	largeLine   = `+{"row": 6834, "name": "generated \"6834\" value", "tags": ["a", "b"]}` + "\n"
)

type LargeGit struct{}

func largeName(index int) string {
	return fmt.Sprintf("packages/module-%03d/generated/file-%05d.json", index%97, index)
}

func (LargeGit) Run(
	string,
	...string,
) (
	out cli.Result,
	err error,
) {
	return cli.Result{}, nil
}

func (LargeGit) Stream(
	_ string,
	out io.Writer,
	args ...string,
) (
	result cli.Result,
	err error,
) {
	if args[len(args)-1] == command.PathsFollow {
		return cli.Result{}, writeEach(out, LargeFiles, func(index int) string {
			name := largeName(index)
			return "diff --git a/" + name + " b/" + name + "\n--- a/" + name + "\n+++ b/" + name +
				"\n@@ -1,1 +1,13 @@\n-b\n" + strings.Repeat(largeLine, 13)
		})
	}
	header := fmt.Sprintf("diff --git a/%[1]s b/%[1]s\n--- /dev/null\n+++ b/%[1]s\n@@ -0,0 +1,90000 @@\n", LargePath)
	if _, err = io.WriteString(out, header); err != nil {
		return cli.Result{}, err
	}
	chunk := strings.Repeat(largeLine, 900)
	return cli.Result{}, writeEach(out, largeChunks, func(int) string { return chunk })
}

func writeEach(
	out io.Writer,
	count int,
	text func(index int) string,
) (
	err error,
) {
	for index := range count {
		_, err = io.WriteString(out, text(index))
		if errors.Is(err, output.ErrEnough) {
			return nil
		}
		if err != nil {
			return err
		}
	}
	return nil
}
