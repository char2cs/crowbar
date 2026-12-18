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
)

func escapedProviders(
	ctx context.Context,
	tag string,
	allowed string,
) (
	escaped []reap.Member,
) {
	tagged, err := exec.CommandContext(ctx, "ps", reap.PsEnvFlags, reap.PsEnvColumns).Output()
	if err != nil {
		return nil
	}
	marker := " " + reap.EnvReapTag + "=" + tag
	carriers := map[int]struct{}{}
	for _, line := range strings.Split(string(tagged), "\n") {
		if pid, ok := reap.TaggedPID(line, marker); ok {
			carriers[pid] = struct{}{}
		}
	}
	images, err := exec.CommandContext(ctx, "ps", psImageFlags, psImageColumns).Output()
	if err != nil {
		return nil
	}
	for _, line := range strings.Split(string(images), "\n") {
		if member, ok := escapedImage(line, carriers, allowed); ok {
			escaped = append(escaped, member)
		}
	}
	return escaped
}

func escapedImage(
	line string,
	carriers map[int]struct{},
	allowed string,
) (
	member reap.Member,
	ok bool,
) {
	pidField, image, found := strings.Cut(strings.TrimSpace(line), " ")
	if !found {
		return reap.Member{}, false
	}
	pid, err := strconv.Atoi(pidField)
	image = strings.TrimSpace(image)
	_, carriesTag := carriers[pid]
	provider := slices.Contains(ProviderCLIs(), filepath.Base(image))
	candidate := err == nil && carriesTag
	if !candidate || !provider {
		return reap.Member{}, false
	}
	if resolved, evalErr := filepath.EvalSymlinks(image); evalErr == nil {
		image = resolved
	}
	if filepath.Dir(image) == allowed {
		return reap.Member{}, false
	}
	return reap.Member{PID: pid, Command: image}, true
}
