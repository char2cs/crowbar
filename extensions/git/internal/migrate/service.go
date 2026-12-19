package migrate

import (
	"fmt"
	"strings"

	"github.com/char2cs/crowbar/extensions/git/internal/migrate/record"
)

const (
	lockPrefix   = "locks/"
	reviewPrefix = "review/"
	movePrefix   = "move/"
)

type Migrator interface {
	Run() error
}

type service struct {
	deps Deps
}

func New(deps Deps) Migrator {
	return &service{deps: deps}
}

func (s *service) Run() error {
	entries, err := s.deps.Handoff.Handoff()
	if err != nil {
		return fmt.Errorf("migrate: read hand-off: %w", err)
	}
	for _, entry := range entries {
		if err = s.carry(entry); err != nil {
			return err
		}
	}
	for _, entry := range entries {
		if err = s.carryMove(entry); err != nil {
			return err
		}
	}
	return nil
}

func (s *service) carry(entry record.Entry) error {
	if owner, found := strings.CutPrefix(entry.Key, lockPrefix); found {
		return s.carryLock(owner, entry)
	}
	if owner, found := strings.CutPrefix(entry.Key, reviewPrefix); found {
		return s.carryViewed(owner, entry)
	}
	return nil
}
