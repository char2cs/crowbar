package provider

import (
	"context"
	"os/exec"
	"path/filepath"
	"slices"
	"strconv"
	"strings"

	"github.com/char2cs/crowbar/api/tests/flows/engine/reap"
)

const (
	psImageFlags   = "-axwwo"
	psImageColumns = "pid=,comm="
	lsofPrefix     = "\nn"
)

func escapedProviders(
	ctx context.Context,
	tag string,
	allowed string,
) (
	escaped []reap.Member,
) {
	tagged, err := reap.Tagged(ctx, tag)
	if err != nil {
		return nil
	}
	carriers := map[int]struct{}{}
	for _, member := range tagged {
		carriers[member.PID] = struct{}{}
	}
	images, err := exec.CommandContext(ctx, "ps", psImageFlags, psImageColumns).Output()
	if err != nil {
		return nil
	}
	for _, line := range strings.Split(string(images), "\n") {
		pid, ok := carriedProvider(line, carriers)
		if !ok {
			continue
		}
		program := programOf(ctx, pid)
		if program != "" && filepath.Dir(program) != allowed {
			escaped = append(escaped, reap.Member{PID: pid, Command: program})
		}
	}
	return escaped
}

func carriedProvider(
	line string,
	carriers map[int]struct{},
) (
	pid int,
	ok bool,
) {
	pidField, image, found := strings.Cut(strings.TrimSpace(line), " ")
	if !found {
		return 0, false
	}
	pid, err := strconv.Atoi(pidField)
	if err != nil {
		return 0, false
	}
	_, carriesTag := carriers[pid]
	isProvider := slices.Contains(CLIs(), filepath.Base(strings.TrimSpace(image)))
	return pid, carriesTag && isProvider
}

func programOf(
	ctx context.Context,
	pid int,
) string {
	cmd := exec.CommandContext(ctx, "lsof", "-a", "-d", "txt", "-Fn")
	cmd.Args = append(cmd.Args, "-p", strconv.Itoa(pid))
	listed, err := cmd.Output()
	if err != nil {
		return ""
	}
	_, after, _ := strings.Cut(string(listed), lsofPrefix)
	program, _, _ := strings.Cut(after, "\n")
	return program
}
