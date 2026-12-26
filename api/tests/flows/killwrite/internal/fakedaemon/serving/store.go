package serving

import (
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"strconv"
	"syscall"

	"github.com/char2cs/crowbar/api/tests/flows/killwrite"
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
	Behaviour Behaviour
	State     model.State
	Armed     int
	Count     int
}

func Load(
	behaviour Behaviour,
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
	if s.Behaviour.Later {
		return s.migrateUpTo(BootSteps - 1)
	}
	return s.FinishBoot()
}

func (s *Store) FinishBoot() error {
	if s.State.Migrated >= BootSteps {
		return nil
	}
	if err := s.migrateUpTo(BootSteps); err != nil {
		return err
	}
	s.Armed = 0
	return nil
}

func (s *Store) migrateUpTo(
	steps int,
) error {
	for s.State.Migrated < steps {
		if err := s.migrateStep(); err != nil {
			return err
		}
	}
	return nil
}

func (s *Store) migrateStep() error {
	s.State.Spaces = append(s.State.Spaces, &model.Space{ID: s.State.Next(model.SpacePrefix)})
	if s.Behaviour.Torn {
		err := s.Commit()
		s.State.Migrated++
		return err
	}
	s.State.Migrated++
	return s.Commit()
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
