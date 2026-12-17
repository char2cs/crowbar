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
	if !slices.Equal(env.Args[:min(len(env.Args), 2)], []string{worktreeVerb, addVerb}) {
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
