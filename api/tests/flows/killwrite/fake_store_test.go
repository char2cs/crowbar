package killwrite_test

import (
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"syscall"
)

const (
	fakeStateFile    = "daemon.json"
	fakeStateMode    = 0o600
	fakeKilledStatus = 137
	fakeCrashStatus  = 3
)

type fakeStore struct {
	behaviour fakeBehaviour
	state     fakeState
	armed     int
	count     int
}

func loadStore(
	behaviour fakeBehaviour,
) (
	*fakeStore,
	error,
) {
	store := &fakeStore{behaviour: behaviour}
	data, err := os.ReadFile(fakeStateFile)
	if errors.Is(err, os.ErrNotExist) {
		return store, nil
	}
	if err != nil {
		return nil, fmt.Errorf("load store: %w", err)
	}
	if err = json.Unmarshal(data, &store.state); err != nil {
		return nil, fmt.Errorf("load store: %w", err)
	}
	return store, nil
}

func (s *fakeStore) commit() error {
	s.count++
	if s.armed > 0 && s.count == s.armed && !(s.behaviour.SkipFirst && s.armed == 1) {
		s.die()
	}
	data, err := json.Marshal(s.state)
	if err != nil {
		return fmt.Errorf("commit: %w", err)
	}
	if err = os.WriteFile(fakeStateFile, data, fakeStateMode); err != nil {
		return fmt.Errorf("commit: %w", err)
	}
	return nil
}

func (s *fakeStore) die() {
	if s.behaviour.Crash {
		syscall.Exit(fakeCrashStatus)
	}
	if s.behaviour.SigKill && syscall.Kill(syscall.Getpid(), syscall.SIGKILL) == nil {
		select {}
	}
	syscall.Exit(fakeKilledStatus)
}
