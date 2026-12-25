package stage

import (
	"context"
	"fmt"
	"os"
	"os/exec"
	"slices"
	"strings"

	"github.com/char2cs/crowbar/api/tests/flows/engine/sandbox"
)

const (
	gitBinary      = "git"
	gitDirFlag     = "-C"
	branchMain     = "main"
	remoteOrigin   = "origin"
	originRelative = "../" + originDirName
	branchWork     = "work"
	quietReceive   = "--receive-pack=git -c receive.autogc=false receive-pack"
)

type gitStep int

const (
	stepInit gitStep = iota
	stepAdd
	stepCommit
	stepBareInit
	stepRemoteAdd
	stepPush
	stepLeaveMain
)

func gitEnvironment() []string {
	return append(os.Environ(),
		"GIT_AUTHOR_NAME=Flows",
		"GIT_AUTHOR_EMAIL=flows@example.invalid",
		"GIT_COMMITTER_NAME=Flows",
		"GIT_COMMITTER_EMAIL=flows@example.invalid",
		"GIT_CONFIG_GLOBAL=/dev/null",
		"GIT_CONFIG_NOSYSTEM=1",
		"GIT_CONFIG_COUNT=1",
		"GIT_CONFIG_KEY_0=maintenance.auto",
		"GIT_CONFIG_VALUE_0=false",
		"GIT_TERMINAL_PROMPT=0",
	)
}

func (s gitStep) command(
	ctx context.Context,
) *exec.Cmd {
	switch s {
	case stepInit:
		return exec.CommandContext(ctx, gitBinary, "init", "-b", branchMain)
	case stepAdd:
		return exec.CommandContext(ctx, gitBinary, "add", "-A")
	case stepCommit:
		return exec.CommandContext(ctx, gitBinary, "commit", "-F", "-")
	case stepBareInit:
		return exec.CommandContext(ctx, gitBinary, "init", "--bare", "-b", branchMain, originRelative)
	case stepRemoteAdd:
		return exec.CommandContext(ctx, gitBinary, "remote", "add", remoteOrigin, originRelative)
	case stepPush:
		return exec.CommandContext(ctx, gitBinary, "push", quietReceive, "-u", remoteOrigin, branchMain)
	case stepLeaveMain:
		return exec.CommandContext(ctx, gitBinary, "checkout", "-q", "-b", branchWork)
	}
	return exec.CommandContext(ctx, gitBinary, "version")
}

func (s gitStep) Run(
	ctx context.Context,
	dir string,
	stdin string,
) error {
	cmd := s.command(ctx)
	cmd.Args = slices.Insert(cmd.Args, 1, gitDirFlag, dir)
	cmd.Dir = sandbox.LaunchDir
	cmd.Env = gitEnvironment()
	cmd.Stdin = strings.NewReader(stdin)
	if output, err := cmd.CombinedOutput(); err != nil {
		return fmt.Errorf("git step %d in %s: %w: %s", s, dir, err, output)
	}
	return nil
}
