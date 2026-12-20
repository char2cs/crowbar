//go:build testhooks

package main

import (
	"log/slog"
	"os"
	"strconv"

	"github.com/char2cs/crowbar/api/internal/option"
)

const (
	killExitCode = 137
	exitAtEnv    = "CROWBAR_TESTHOOKS_EXIT_AT"
)

func newHookExit() hookExit {
	return armedFromEnv(os.Getenv(exitAtEnv), func() { os.Exit(killExitCode) })
}

func armedFromEnv(
	raw string,
	exit func(),
) (
	trigger *exitTrigger,
) {
	trigger = &exitTrigger{exit: exit}
	if raw == "" {
		return trigger
	}
	n, err := strconv.ParseInt(raw, 10, 64)
	if err != nil || n < 1 {
		slog.Warn("testhooks: exit-at ignored", "env", exitAtEnv, "value", raw)
		return trigger
	}
	trigger.arm(exitRequest{Commit: n})
	return trigger
}

func commitOptions(
	exit hookExit,
) []option.Option {
	return []option.Option{option.WithCommitHook(exit.observe)}
}
