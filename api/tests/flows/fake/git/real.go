package main

import (
	"context"
	"errors"
	"os"
	"os/exec"
	"path/filepath"
)

const (
	executableBits = 0o111
	gitName        = "git"
	exitNoGit      = 127
)

func realGit(
	ctx context.Context,
	self string,
	path string,
) func(args []string) int {
	return func(args []string) int {
		binary, err := find(self, path)
		if err != nil {
			return exitNoGit
		}
		command := exec.CommandContext(ctx, binary, args...)
		command.Stdin, command.Stdout, command.Stderr = os.Stdin, os.Stdout, os.Stderr
		runErr := command.Run()
		var exited *exec.ExitError
		if errors.As(runErr, &exited) {
			return exited.ExitCode()
		}
		if runErr != nil {
			return exitNoGit
		}
		return exitClean
	}
}

func find(
	self string,
	path string,
) (
	string,
	error,
) {
	for _, dir := range filepath.SplitList(path) {
		candidate := filepath.Join(dir, gitName)
		if dir == "" || sameFile(candidate, self) {
			continue
		}
		if isExecutableFile(candidate) {
			return candidate, nil
		}
	}
	return "", exec.ErrNotFound
}

func sameFile(
	a string,
	b string,
) bool {
	first, err := os.Stat(a)
	if err != nil {
		return false
	}
	second, err := os.Stat(b)
	return err == nil && os.SameFile(first, second)
}

func isExecutableFile(
	path string,
) bool {
	info, err := os.Stat(path)
	return err == nil && !info.IsDir() && info.Mode()&executableBits != 0
}
