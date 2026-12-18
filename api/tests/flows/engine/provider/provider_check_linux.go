package provider

import (
	"context"
	"os"
	"path/filepath"
	"slices"
	"strconv"
	"strings"

	"github.com/char2cs/crowbar/api/tests/flows/engine/reap"
)

const (
	procRoot    = "/proc"
	procEnviron = "environ"
	procCmdline = "cmdline"
	procExe     = "exe"
	procNUL     = "\x00"
)

func escapedProviders(
	ctx context.Context,
	tag string,
	allowed string,
) (
	escaped []reap.Member,
) {
	entries, err := os.ReadDir(procRoot)
	if err != nil {
		return nil
	}
	marker := procNUL + reap.EnvReapTag + "=" + tag + procNUL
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
	member reap.Member,
	ok bool,
) {
	dir := filepath.Join(procRoot, strconv.Itoa(pid))
	environ, err := os.ReadFile(filepath.Clean(filepath.Join(dir, procEnviron)))
	if err != nil || !strings.Contains(procNUL+string(environ), marker) {
		return reap.Member{}, false
	}
	cmdline, err := os.ReadFile(filepath.Clean(filepath.Join(dir, procCmdline)))
	if err != nil {
		return reap.Member{}, false
	}
	argv0, _, _ := strings.Cut(string(cmdline), procNUL)
	if !slices.Contains(ProviderCLIs(), filepath.Base(argv0)) {
		return reap.Member{}, false
	}
	exe, err := os.Readlink(filepath.Join(dir, procExe))
	if err != nil || filepath.Dir(exe) == allowed {
		return reap.Member{}, false
	}
	return reap.Member{PID: pid, Command: exe}, true
}
