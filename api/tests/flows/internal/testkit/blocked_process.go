package testkit

import (
	"os"
	"os/signal"
	"syscall"
	"testing"
)

const blockedEnv = "CROWBAR_FLOWS_BLOCKED"

func BlockedMain(m *testing.M) int {
	if os.Getenv(blockedEnv) == "" {
		return m.Run()
	}
	Block()
	return 0
}

func BlockedEnv() []string {
	return []string{blockedEnv + "=1"}
}

func Block() {
	woken := make(chan os.Signal, 1)
	signal.Notify(woken, syscall.SIGUSR1)
	<-woken
}
