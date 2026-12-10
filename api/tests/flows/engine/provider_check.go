package engine

import (
	"context"
	"os"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
)

const (
	procRoot    = "/proc"
	procEnviron = "environ"
	procCmdline = "cmdline"
	procExe     = "exe"
	procNUL     = "\x00"
)

func VerifyProviders(
	ctx context.Context,
	tag string,
	fakes string,
) error {
	if fakes == "" {
		return nil
	}
	allowed, err := filepath.EvalSymlinks(fakes)
	if err != nil {
		allowed = filepath.Clean(fakes)
	}
	escaped := escapedProviders(ctx, tag, allowed)
	if len(escaped) == 0 {
		return nil
	}
	return &ProviderEscapeError{Members: escaped}
}

func escapedProviders(
	ctx context.Context,
	tag string,
	allowed string,
) (
	escaped []Member,
) {
	entries, err := os.ReadDir(procRoot)
	if err != nil {
		return nil
	}
	marker := procNUL + EnvReapTag + "=" + tag + procNUL
	for _, entry := range entries {
		if ctx.Err() != nil {
			return escaped
		}
		pid, convErr := strconv.Atoi(entry.Name())
		if convErr != nil {
			continue
		}
		if member, ok := escapedMember(pid, marker, allowed); ok {
			escaped = append(escaped, member)
		}
	}
	return escaped
}

func escapedMember(
	pid int,
	marker string,
	allowed string,
) (
	member Member,
	ok bool,
) {
	dir := filepath.Join(procRoot, strconv.Itoa(pid))
	environ, err := os.ReadFile(filepath.Clean(filepath.Join(dir, procEnviron)))
	if err != nil || !strings.Contains(procNUL+string(environ), marker) {
		return Member{}, false
	}
	cmdline, err := os.ReadFile(filepath.Clean(filepath.Join(dir, procCmdline)))
	if err != nil {
		return Member{}, false
	}
	argv0, _, _ := strings.Cut(string(cmdline), procNUL)
	if !slices.Contains(ProviderCLIs(), filepath.Base(argv0)) {
		return Member{}, false
	}
	exe, err := os.Readlink(filepath.Join(dir, procExe))
	if err != nil || filepath.Dir(exe) == allowed {
		return Member{}, false
	}
	return Member{PID: pid, Command: exe}, true
}
