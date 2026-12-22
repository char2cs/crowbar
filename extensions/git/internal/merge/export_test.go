package merge_test

import (
	"io/fs"
	"strings"

	"github.com/char2cs/crowbar/extensions/git/internal/cli"
	"github.com/char2cs/crowbar/extensions/git/internal/cli/file"
)

type buffer struct {
	messages []string
}

func (l *buffer) Warn(message string) {
	l.messages = append(l.messages, message)
}

func (l *buffer) Messages() []string {
	return l.messages
}

func NewRecorder() Recorder {
	return &buffer{}
}

type Recorder interface {
	Warn(message string)
	Messages() []string
}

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
	Stat(path string) (
		entry file.Entry,
		err error,
	)
	Calls() []string
}

func NewScript(sc Script) (git Git) {
	scripted := &scriptedGit{script: sc, present: map[string]bool{}, unmerged: sc.UnmergedBefore}
	for _, name := range sc.Existing {
		scripted.present[scriptGit+name] = true
	}
	git = scripted
	return git
}

type Script struct {
	Merge          cli.Result
	Abort          cli.Result
	Marker         string
	Unmerged       bool
	UnmergedBefore bool
	Existing       []string
	Failures       map[string]error
}

type scriptedGit struct {
	script   Script
	present  map[string]bool
	unmerged bool
	calls    []string
}

func (g *scriptedGit) Calls() []string {
	return g.calls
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
	entry file.Entry,
	err error,
) {
	if g.present[path] {
		return file.Entry{}, nil
	}
	return file.Entry{}, fs.ErrNotExist
}
