package process

import (
	"fmt"
	"io"
	"os"
	"os/signal"
	"path/filepath"
	"strconv"
	"strings"
	"syscall"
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

func block() {
	woken := make(chan os.Signal, 1)
	signal.Notify(woken, syscall.SIGUSR1)
	<-woken
}

func runHelper(
	mode string,
	payload string,
) int {
	switch mode {
	case "stdout":
		return writeTo(os.Stdout, payload)
	case "stderr":
		return writeTo(os.Stderr, payload)
	case "flood":
		return flood(payload)
	case "exit":
		return exitCode(payload)
	case "block":
		block()
	case "fork":
		return forkGrandchild()
	case "cat":
		return copyStdin()
	case "env":
		return writeTo(os.Stdout, os.Getenv(HelperPayload))
	case "pwd":
		return printWorkingDir()
	}
	return 0
}

func writeTo(
	w io.Writer,
	text string,
) int {
	if _, err := fmt.Fprint(w, text); err != nil {
		return 1
	}
	return 0
}

func flood(
	payload string,
) int {
	count, err := strconv.Atoi(payload)
	if err != nil {
		return 1
	}
	for range count {
		if writeTo(os.Stdout, strings.Repeat("x", floodChunk)) != 0 {
			return 1
		}
	}
	return 0
}

func exitCode(
	payload string,
) int {
	code, err := strconv.Atoi(payload)
	if err != nil {
		return 1
	}
	return code
}

func copyStdin() int {
	if _, err := io.Copy(os.Stdout, os.Stdin); err != nil {
		return 1
	}
	return 0
}

func printWorkingDir() int {
	wd, err := os.Getwd()
	if err != nil {
		return 1
	}
	resolved, err := filepath.EvalSymlinks(wd)
	if err == nil {
		wd = resolved
	}
	return writeTo(os.Stdout, wd)
}

func forkGrandchild() int {
	self, err := os.Executable()
	if err != nil {
		return 1
	}
	grandchild, err := os.StartProcess(self, []string{self}, &os.ProcAttr{Env: HelperEnv("block", "")})
	if err != nil {
		return 1
	}
	if _, err := fmt.Fprintln(os.Stdout, os.Getpid(), grandchild.Pid); err != nil {
		return 1
	}
	block()
	return 0
}
