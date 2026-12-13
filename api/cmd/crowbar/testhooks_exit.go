//go:build testhooks

package main

import (
	"os"

	"github.com/char2cs/crowbar/api/internal"
)

const killExitCode = 137

func newHookExit() hookExit {
	return &exitTrigger{exit: func() { os.Exit(killExitCode) }}
}

func commitOptions(
	exit hookExit,
) []internal.Option {
	return []internal.Option{internal.WithCommitHook(exit.observe)}
}
