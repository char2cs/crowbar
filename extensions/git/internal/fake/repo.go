package fake

import (
	"os"
	"path/filepath"
	"strings"

	"github.com/char2cs/crowbar/extensions/git/internal/fake/expect"
	"github.com/char2cs/crowbar/extensions/git/internal/fake/fault"
	"github.com/char2cs/crowbar/extensions/git/internal/fake/process"
)

const (
	gitTemplate     = "git"
	fixtureBranch   = "main"
	fixtureFile     = "a.txt"
	fixtureContent  = "a\n"
	fixtureSubject  = "first"
	fixtureFileMode = 0o600
	fixtureDirMode  = 0o750
)

type Repo struct {
	t    expect.Reporter
	dir  string
	exec *process.Exec
}

func NewRepo(t expect.Reporter) (repo *Repo) {
	t.Helper()
	repo = &Repo{t: t, dir: t.TempDir(), exec: process.NewExec(fault.NewFaults(), t.TempDir())}
	repo.Git("init", "--quiet", "--initial-branch="+fixtureBranch)
	repo.Write(fixtureFile, fixtureContent)
	repo.Git("add", fixtureFile)
	repo.Git("commit", "--quiet", "-m", fixtureSubject)
	return repo
}

func (r *Repo) Dir() string {
	return r.dir
}

func (r *Repo) Process() *process.Exec {
	return r.exec
}

func (r *Repo) Write(
	name string,
	content string,
) {
	r.t.Helper()
	path := filepath.Join(r.dir, name)
	if err := os.MkdirAll(filepath.Dir(path), fixtureDirMode); err != nil {
		r.t.Fatalf("create directory for %s: %v", name, err)
	}
	if err := os.WriteFile(path, []byte(content), fixtureFileMode); err != nil {
		r.t.Fatalf("write %s: %v", name, err)
	}
}

func (r *Repo) Git(args ...string) string {
	r.t.Helper()
	child, err := r.exec.Run(process.Command{Template: gitTemplate, Args: args, Cwd: r.dir})
	if err != nil {
		r.t.Fatalf("git %s: %v", strings.Join(args, " "), err)
	}
	stdout, stderr := child.Output()
	exit, err := child.Wait()
	if err != nil || exit != 0 {
		r.t.Fatalf("git %s exited %d (%v): %s", strings.Join(args, " "), exit, err, stderr)
	}
	return strings.TrimSpace(string(stdout))
}
