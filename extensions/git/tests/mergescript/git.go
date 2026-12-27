package mergescript

import (
	"io"
	"io/fs"
	"strings"

	"github.com/char2cs/crowbar/extensions/git/internal/cli"
	"github.com/char2cs/crowbar/extensions/git/internal/cli/port"
	"github.com/char2cs/crowbar/extensions/git/tests/fake/gitport"
)

const (
	Dir       = "/repo"
	scriptGit = "/repo/.git/"
	MergeCmd  = "merge --no-ff --no-edit -- feat"
)

type Git interface {
	Run(
		dir string,
		args ...string,
	) (
		result cli.Result,
		err error,
	)
	Stream(
		dir string,
		out io.Writer,
		args ...string,
	) (
		result cli.Result,
		err error,
	)
	Feed(
		dir string,
		input []byte,
		args ...string,
	) (
		result cli.Result,
		err error,
	)
	Read(
		path string,
		offset uint64,
		length uint32,
	) (
		data []byte,
		err error,
	)
	Stat(path string) (
		entry port.Entry,
		err error,
	)
	Calls() []string
}

type scriptedGit struct {
	script   Script
	present  map[string]bool
	unmerged bool
	calls    []string
}

func NewScript(sc Script) (git Git) {
	scripted := &scriptedGit{script: sc, present: map[string]bool{}, unmerged: sc.UnmergedBefore}
	for _, name := range sc.Existing {
		scripted.present[scriptGit+name] = true
	}
	git = scripted
	return git
}

func (g *scriptedGit) Calls() []string {
	return g.calls
}

func (g *scriptedGit) Stream(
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

func (g *scriptedGit) Feed(
	dir string,
	_ []byte,
	args ...string,
) (
	result cli.Result,
	err error,
) {
	return g.Run(dir, args...)
}

func (g *scriptedGit) Run(
	_ string,
	args ...string,
) (
	result cli.Result,
	err error,
) {
	call := strings.Join(args, " ")
	g.calls = append(g.calls, call)
	if failure, found := g.script.Failures[call]; found {
		return cli.Result{}, failure
	}
	switch call {
	case "rev-parse --git-dir":
		return cli.Result{Stdout: ".git\n"}, nil
	case "rev-parse HEAD":
		return cli.Result{Stdout: "tip\n"}, nil
	case "ls-files --unmerged":
		return g.listUnmerged(), nil
	case MergeCmd:
		return g.startMerge(), nil
	case "merge --abort", "rebase --abort", "reset --merge":
		return g.finishAbort(), nil
	}
	return cli.Result{}, nil
}

func (g *scriptedGit) listUnmerged() cli.Result {
	if g.unmerged {
		return cli.Result{Stdout: "100644 abc 1\ta.txt\n"}
	}
	return cli.Result{}
}

func (g *scriptedGit) startMerge() cli.Result {
	if g.script.Marker != "" {
		g.present[scriptGit+g.script.Marker] = true
	}
	g.unmerged = g.unmerged || g.script.Unmerged
	return g.script.Merge
}

func (g *scriptedGit) finishAbort() cli.Result {
	if g.script.Abort.ExitCode == 0 {
		g.present = map[string]bool{}
	}
	return g.script.Abort
}

func (g *scriptedGit) Stat(path string) (
	entry port.Entry,
	err error,
) {
	if g.present[path] {
		return port.Entry{}, nil
	}
	return port.Entry{}, fs.ErrNotExist
}

func (g *scriptedGit) Read(
	string,
	uint64,
	uint32,
) (
	data []byte,
	err error,
) {
	return nil, fs.ErrNotExist
}
