package main

import (
	"context"
	"log/slog"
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
		return delegate(ctx, binary, args)
	}
}

func delegate(
	ctx context.Context,
	binary string,
	args []string,
) int {
	process, err := os.StartProcess(binary, append([]string{binary}, args...), &os.ProcAttr{Files: []*os.File{os.Stdin, os.Stdout, os.Stderr}})
	if err != nil {
		return exitNoGit
	}
	stop := context.AfterFunc(ctx, func() { kill(process) })
	defer stop()
	state, err := process.Wait()
	if err != nil {
		return exitNoGit
	}
	return state.ExitCode()
}

func kill(
	process *os.Process,
) {
	if err := process.Kill(); err != nil {
		slog.Debug("fake git: kill the real git", "error", err)
	}
}

func find(
	self string,
	path string,
) (
	string,
	error,
) {
	own, err := os.Stat(self)
	for _, dir := range filepath.SplitList(path) {
		if dir == "" {
			continue
		}
		candidate, found := executableIn(dir)
		if found && !isSelf(own, err, candidate) {
			return filepath.Join(dir, gitName), nil
		}
	}
	return "", exec.ErrNotFound
}

func executableIn(
	dir string,
) (
	info os.FileInfo,
	found bool,
) {
	root, err := os.OpenRoot(dir)
	if err != nil {
		return nil, false
	}
	info, statErr := root.Stat(gitName)
	if closeErr := root.Close(); closeErr != nil || statErr != nil {
		return nil, false
	}
	return info, !info.IsDir() && info.Mode()&executableBits != 0
}

func isSelf(
	own os.FileInfo,
	ownErr error,
	candidate os.FileInfo,
) bool {
	return ownErr == nil && os.SameFile(own, candidate)
}
