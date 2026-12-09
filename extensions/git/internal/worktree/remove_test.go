package worktree_test

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/char2cs/crowbar/extensions/git/internal/worktree"
)

const (
	removeRepo = "/work/repo"
	removeRoot = "/h/projects"
	removePath = "/h/projects/a/wt"
)

type removeCase struct {
	name         string
	remove       func(s *worktree.Service)
	reply        worktree.Result
	wantCommands []string
	wantWarning  string
}

func (c removeCase) run(t *testing.T) {
	runner := &scriptedRunner{reply: func(worktree.Request) worktree.Result {
		return c.reply
	}}
	log := &recorder{}
	c.remove(worktree.New(runner, log, []string{removeRoot}))
	requireEqual(t, runner.subcommands(), c.wantCommands)
	if c.wantWarning == "" {
		requireEqual(t, log.messages, []string(nil))
		return
	}
	requireEqual(t, log.mentions(c.wantWarning), true)
}

func TestRemove(t *testing.T) {
	cases := []removeCase{
		{
			name:         "a worktree under a root is removed",
			remove:       func(s *worktree.Service) { s.Remove(removeRepo, removePath) },
			wantCommands: []string{"worktree remove " + removePath},
		},
		{
			name:         "force adds the flag",
			remove:       func(s *worktree.Service) { s.ForceRemove(removeRepo, removePath) },
			wantCommands: []string{"worktree remove --force " + removePath},
		},
		{
			name:        "a checkout outside every root is left in place",
			remove:      func(s *worktree.Service) { s.ForceRemove(removeRepo, "/home/me/code/wt") },
			wantWarning: "not a worktree Crowbar created; leaving it in place",
		},
		{
			name:        "the repository itself is never removed",
			remove:      func(s *worktree.Service) { s.ForceRemove(removePath, removePath) },
			wantWarning: "leaving it in place",
		},
		{
			name:         "a failing remove is logged and the caller goes on",
			remove:       func(s *worktree.Service) { s.Remove(removeRepo, removePath) },
			reply:        failReply(128, "fatal: not a working tree"),
			wantCommands: []string{"worktree remove " + removePath},
			wantWarning:  "worktree remove failed (continuing)",
		},
	}
	for _, tc := range cases {
		t.Run(tc.name, tc.run)
	}
}

func TestRemoveDeletesARealWorktree(t *testing.T) {
	r := newRig(t)
	r.git("worktree", "add", "--quiet", "-b", featBranch, r.path("wt"))
	r.service.Remove(r.repo.Dir(), r.path("wt"))
	entries, err := r.service.List(r.repo.Dir())
	requireNoError(t, err)
	requireEqual(t, len(entries), 1)
}

func TestOnlyForceRemovesADirtyWorktree(t *testing.T) {
	r := newRig(t)
	r.git("worktree", "add", "--quiet", "-b", featBranch, r.path("wt"))
	requireNoError(t, os.WriteFile(filepath.Join(r.path("wt"), "a.txt"), []byte("dirty\n"), 0o600))
	r.service.Remove(r.repo.Dir(), r.path("wt"))
	kept, err := r.service.List(r.repo.Dir())
	requireNoError(t, err)
	requireEqual(t, len(kept), 2)
	requireEqual(t, r.log.mentions("worktree remove failed (continuing)"), true)
	r.service.ForceRemove(r.repo.Dir(), r.path("wt"))
	gone, err := r.service.List(r.repo.Dir())
	requireNoError(t, err)
	requireEqual(t, len(gone), 1)
}
