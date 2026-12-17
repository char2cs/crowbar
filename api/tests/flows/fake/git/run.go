package main

import (
	"fmt"
	"slices"
)

const (
	exitClean       = 0
	exitInterrupted = 1
	exitWriteFailed = 3
	worktreeVerb    = "worktree"
	addVerb         = "add"
	versionFlag     = "--version"
	versionLine     = "git version 0.0.0 (flows fake)\n"
)

func Run(
	env Environment,
) int {
	if slices.Equal(env.Args, []string{versionFlag}) {
		return say(env)
	}
	if !isWorktreeAdd(env.Args) {
		return env.Real(env.Args)
	}
	<-env.Done
	return exitInterrupted
}

func say(
	env Environment,
) int {
	if _, err := fmt.Fprint(env.Stdout, versionLine); err != nil {
		return exitWriteFailed
	}
	return exitClean
}

func isWorktreeAdd(
	args []string,
) bool {
	return len(args) >= 2 && args[0] == worktreeVerb && args[1] == addVerb
}
