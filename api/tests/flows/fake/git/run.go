package main

import (
	"fmt"
	"slices"
)

const (
	exitClean       = 0
	exitInterrupted = 1
	exitWriteFailed = 3
	versionFlag     = "--version"
	versionLine     = "git version 0.0.0 (flows fake)\n"
)

var hungCommand = []string{"worktree", "add"}

func Run(
	env Environment,
) int {
	if slices.Equal(env.Args, []string{versionFlag}) {
		return say(env)
	}
	if !slices.Equal(env.Args[:min(len(env.Args), len(hungCommand))], hungCommand) {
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
