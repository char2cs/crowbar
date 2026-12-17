package testutil

import (
	"context"
	"fmt"
	"os"
	"os/exec"
	"slices"
	"strconv"
	"strings"
	"testing"
	"time"
)

const (
	leakRunEnv     = "CRWB_TEST_RUN"
	leakGrace      = 5 * time.Second
	leakPollPeriod = 10 * time.Millisecond
)

func RunWithoutLeaks(m *testing.M) {
	run := fmt.Sprintf("%d-%d", os.Getpid(), time.Now().UnixNano())
	if err := os.Setenv(leakRunEnv, run); err != nil {
		fmt.Fprintln(os.Stderr, "leak check:", err)
		os.Exit(1)
	}
	code := m.Run()
	if code == 0 {
		code = awaitNoSurvivors(leakRunEnv + "=" + run)
	}
	os.Exit(code)
}

func awaitNoSurvivors(entry string) int {
	deadline := time.Now().Add(leakGrace)
	ticker := time.NewTicker(leakPollPeriod)
	defer ticker.Stop()
	for {
		left, err := survivors(entry)
		if err != nil {
			fmt.Fprintln(os.Stderr, "leak check:", err)
			return 1
		}
		if len(left) == 0 {
			return 0
		}
		if time.Now().After(deadline) {
			fmt.Fprintf(os.Stderr, "leak check: processes outlived the tests: %v\n", left)
			return 1
		}
		<-ticker.C
	}
}

func survivors(
	entry string,
) (
	left []string,
	err error,
) {
	cmd := exec.CommandContext(context.Background(), "ps", "-axeww", "-o", "pid=,command=")
	cmd.Env = withoutEnv(os.Environ(), leakRunEnv+"=")
	out, err := cmd.Output()
	if err != nil {
		return nil, fmt.Errorf("list processes: %w", err)
	}
	self := strconv.Itoa(os.Getpid())
	for line := range strings.SplitSeq(string(out), "\n") {
		fields := strings.Fields(line)
		carriesMarker := len(fields) > 0 && slices.Contains(fields, entry)
		if carriesMarker && fields[0] != self {
			left = append(left, fields[0])
		}
	}
	return left, nil
}

func withoutEnv(
	env []string,
	prefix string,
) (
	kept []string,
) {
	kept = make([]string, 0, len(env))
	for _, kv := range env {
		if !strings.HasPrefix(kv, prefix) {
			kept = append(kept, kv)
		}
	}
	return kept
}
