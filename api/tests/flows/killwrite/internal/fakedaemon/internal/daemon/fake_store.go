package daemon

import (
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"strconv"
	"syscall"

	"github.com/char2cs/crowbar/api/tests/flows/killwrite"
	"github.com/char2cs/crowbar/api/tests/flows/killwrite/internal/fakedaemon/behaviour"
	"github.com/char2cs/crowbar/api/tests/flows/killwrite/internal/fakedaemon/internal/world"
)

const (
	fakeStateFile    = "daemon.json"
	fakeStateMode    = 0o600
	fakeKilledStatus = 137
	fakeBootSteps    = 3
)

type fakeStore struct {
	behaviour behaviour.FakeBehaviour
	state     world.FakeState
	armed     int
	count     int
}

func LoadStore(
	behaviour behaviour.FakeBehaviour,
) (
	store *fakeStore,
	err error,
) {
	store = &fakeStore{behaviour: behaviour}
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

func (s *fakeStore) MigrateBoot() error {
	if raw := os.Getenv(killwrite.EnvExitAt); raw != "" {
		armed, err := strconv.Atoi(raw)
		if err != nil {
			return fmt.Errorf("migrate boot: %w", err)
		}
		s.armed, s.count = armed, 0
	}
	for s.state.Migrated < fakeBootSteps {
		s.state.Spaces = append(s.state.Spaces, &world.FakeSpace{ID: s.state.Next(spacePrefix)})
		if !s.behaviour.Torn {
			s.state.Migrated++
		}
		if err := s.commit(); err != nil {
			return err
		}
		if s.behaviour.Torn {
			s.state.Migrated++
		}
	}
	s.armed = 0
	return nil
}

func (s *fakeStore) commit() error {
	s.count++
	reached := s.armed > 0 && s.count == s.armed
	skipped := s.behaviour.SkipFirst && s.armed == 1
	if reached && !skipped {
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
		syscall.Exit(behaviour.CrashStatus)
	}
	if s.behaviour.SigKill && syscall.Kill(syscall.Getpid(), syscall.SIGKILL) == nil {
		select {}
	}
	syscall.Exit(fakeKilledStatus)
}
