package sampler

import (
	"context"
	"fmt"
	"os/exec"
	"strconv"
	"strings"
)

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
	out, err := exec.CommandContext(ctx, "ps", "-o", "rss=", "-p", strconv.Itoa(pid)).Output()
	if err != nil {
		return 0, fmt.Errorf("read rss of %d: %w", pid, err)
	}
	return parseRSS(string(out))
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
