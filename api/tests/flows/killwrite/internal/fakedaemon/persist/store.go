package persist

import (
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"strconv"
	"syscall"

	"github.com/char2cs/crowbar/api/tests/flows/killwrite"
	"github.com/char2cs/crowbar/api/tests/flows/killwrite/internal/fakedaemon/flags"
	"github.com/char2cs/crowbar/api/tests/flows/killwrite/internal/fakedaemon/model"
)

const (
	stateFile    = "daemon.json"
	stateMode    = 0o600
	killedStatus = 137
	CrashStatus  = 3
	BootSteps    = 3
)

type Store struct {
	Behaviour flags.Set
	State     model.State
	Armed     int
	Count     int
}

func Load(
	behaviour flags.Set,
) (
	store *Store,
	err error,
) {
	store = &Store{Behaviour: behaviour}
	data, err := os.ReadFile(stateFile)
	if errors.Is(err, os.ErrNotExist) {
		return store, nil
	}
	if err != nil {
		return nil, fmt.Errorf("load store: %w", err)
	}
	if err = json.Unmarshal(data, &store.State); err != nil {
		return nil, fmt.Errorf("load store: %w", err)
	}
	return store, nil
}

func (s *Store) MigrateBoot() error {
	if raw := os.Getenv(killwrite.EnvExitAt); raw != "" {
		armed, err := strconv.Atoi(raw)
		if err != nil {
			return fmt.Errorf("migrate boot: %w", err)
		}
		s.Armed, s.Count = armed, 0
	}
	for s.State.Migrated < BootSteps {
		s.State.Spaces = append(s.State.Spaces, &model.Space{ID: s.State.Next(model.SpacePrefix)})
		if !s.Behaviour.Torn {
			s.State.Migrated++
		}
		if err := s.Commit(); err != nil {
			return err
		}
		if s.Behaviour.Torn {
			s.State.Migrated++
		}
	}
	s.Armed = 0
	return nil
}

func (s *Store) Commit() error {
	s.Count++
	reached := s.Armed > 0 && s.Count == s.Armed
	skipped := s.Behaviour.SkipFirst && s.Armed == 1
	if reached && !skipped {
		s.die()
	}
	data, err := json.Marshal(s.State)
	if err != nil {
		return fmt.Errorf("commit: %w", err)
	}
	if err = os.WriteFile(stateFile, data, stateMode); err != nil {
		return fmt.Errorf("commit: %w", err)
	}
	return nil
}

func (s *Store) die() {
	if s.Behaviour.Crash {
		syscall.Exit(CrashStatus)
	}
	if s.Behaviour.SigKill && syscall.Kill(syscall.Getpid(), syscall.SIGKILL) == nil {
		select {}
	}
	syscall.Exit(killedStatus)
}
