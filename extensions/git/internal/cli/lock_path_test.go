package cli_test

import (
	"testing"
	"time"

	"github.com/char2cs/crowbar/extensions/git/internal/cli"
)

type lockPathCase struct {
	name        string
	stderr      string
	wantRemoved bool
}

func (c lockPathCase) run(t *testing.T) {
	output := lockedReply(c.stderr + "index.lock': File exists")
	r := newRig(output, output, output, output)
	seedLock(t, r, time.Hour)
	_, err := r.runner.Run(cli.Request{Template: cli.TemplateGit, Cwd: repoDir})
	requireNoError(t, err)
	requireEqual(t, r.lockRemoved(), c.wantRemoved)
}

func TestLockPathIsReadFromStderr(t *testing.T) {
	cases := []lockPathCase{
		{name: "plain message", stderr: "fatal: Unable to create '/repo/.git/", wantRemoved: true},
		{name: "skips a non lock path before the lock", stderr: "Unable to create '/repo/other': x\nUnable to create '/repo/.git/", wantRemoved: true},
		{name: "no path in message"},
	}
	for _, tc := range cases {
		t.Run(tc.name, tc.run)
	}
}
