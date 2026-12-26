package sampler

import (
	"context"
	"errors"
	"fmt"
	"os/exec"
	"strconv"
	"strings"
)

const psColumns = 2

var ErrNoProcess = errors.New("sampler: no such process")

type RSSReader func(
	ctx context.Context,
	pid int,
) (
	kib int64,
	err error,
)

func PS(
	ctx context.Context,
	pid int,
) (
	kib int64,
	err error,
) {
	out, err := exec.CommandContext(ctx, "ps", "-A", "-o", "pid=,rss=").Output()
	if err != nil {
		return 0, fmt.Errorf("read rss of %d: %w", pid, err)
	}
	for _, line := range strings.Split(string(out), "\n") {
		fields := strings.Fields(line)
		if len(fields) == psColumns && fields[0] == strconv.Itoa(pid) {
			return parseRSS(fields[1])
		}
	}
	return 0, fmt.Errorf("read rss of %d: %w", pid, ErrNoProcess)
}

func parseRSS(
	text string,
) (
	kib int64,
	err error,
) {
	if kib, err = strconv.ParseInt(strings.TrimSpace(text), 10, 64); err != nil {
		return 0, fmt.Errorf("parse rss %q: %w", text, err)
	}
	return kib, nil
}
