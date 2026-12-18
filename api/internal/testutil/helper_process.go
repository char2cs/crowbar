package testutil

import (
	"context"
	"fmt"
	"io"
	"os"
	osexec "os/exec"
	"path/filepath"
	"strconv"
	"strings"
	"testing"
)

const (
	HelperMode    = "CROWBAR_SPAWN_HELPER"
	HelperPayload = "HELPER_PAYLOAD"
	floodChunk    = 1024
)

func HelperEnv(
	mode string,
	payload string,
) []string {
	return append(os.Environ(), HelperMode+"="+mode, HelperPayload+"="+payload)
}

func HelperMain(m *testing.M) int {
	mode := os.Getenv(HelperMode)
	if mode == "" {
		return m.Run()
	}
	return runHelper(mode, os.Getenv(HelperPayload))
}

func runHelper(
	mode string,
	payload string,
) int {
	switch mode {
	case "stdout":
		_, _ = fmt.Fprint(os.Stdout, payload)
	case "stderr":
		_, _ = fmt.Fprint(os.Stderr, payload)
	case "flood":
		count, _ := strconv.Atoi(payload)
		for range count {
			_, _ = fmt.Fprint(os.Stdout, strings.Repeat("x", floodChunk))
		}
	case "exit":
		code, _ := strconv.Atoi(payload)
		return code
	case "block":
		select {}
	case "fork":
		return forkGrandchild()
	case "cat":
		_, _ = io.Copy(os.Stdout, os.Stdin)
	case "env":
		_, _ = fmt.Fprint(os.Stdout, os.Getenv(HelperPayload))
	case "pwd":
		wd, _ := os.Getwd()
		resolved, err := filepath.EvalSymlinks(wd)
		if err == nil {
			wd = resolved
		}
		_, _ = fmt.Fprint(os.Stdout, wd)
	}
	return 0
}

func forkGrandchild() int {
	grandchild := osexec.CommandContext(context.Background(), os.Args[0])
	grandchild.Env = HelperEnv("block", "")
	if err := grandchild.Start(); err != nil {
		return 1
	}
	_, _ = fmt.Fprintln(os.Stdout, os.Getpid(), grandchild.Process.Pid)
	select {}
}
