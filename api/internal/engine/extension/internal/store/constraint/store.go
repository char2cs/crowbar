package constraint

import (
	"context"
	"encoding/json"
	"fmt"
	"sync"

	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/model/ceiling"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/model/fault"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/store/constraint/ruleset"
	"github.com/char2cs/crowbar/api/internal/engine/extension/port"
)

type Store interface {
	Clear(
		ctx context.Context,
		extension string,
		folder string,
	) error
	Constraints(
		ctx context.Context,
		extension string,
		folder string,
	) (
		rules []ruleset.Rule,
		err error,
	)
	DropExtension(
		ctx context.Context,
		extension string,
	) error
	DropFileWrite(
		ctx context.Context,
		extension string,
		covered func(folder string) bool,
	) error
	Set(
		ctx context.Context,
		extension string,
		folder string,
		rules []ruleset.Rule,
	) error
}
type store struct {
	mu      sync.Mutex
	records port.Store[Record, string]
}

func New(
	records port.Store[Record, string],
) Store {
	return &store{records: records}
}

func (s *store) Clear(
	ctx context.Context,
	extension string,
	folder string,
) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	kept, err := s.load(ctx, extension)
	if err != nil {
		return err
	}
	delete(kept, folder)
	return s.store(ctx, extension, kept)
}

func (s *store) Constraints(
	ctx context.Context,
	extension string,
	folder string,
) (
	rules []ruleset.Rule,
	err error,
) {
	s.mu.Lock()
	defer s.mu.Unlock()
	kept, err := s.load(ctx, extension)
	if err != nil {
		return nil, err
	}
	return kept[folder], nil
}

func (s *store) DropExtension(
	ctx context.Context,
	extension string,
) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.delete(ctx, extension)
}

func (s *store) DropFileWrite(
	ctx context.Context,
	extension string,
	covered func(folder string) bool,
) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	kept, err := s.load(ctx, extension)
	if err != nil {
		return err
	}
	for folder, rules := range kept {
		if covered(folder) {
			withoutFileWrite(kept, folder, rules)
		}
	}
	return s.store(ctx, extension, kept)
}

func withoutFileWrite(
	kept folders,
	folder string,
	rules []ruleset.Rule,
) {
	remaining := make([]ruleset.Rule, 0, len(rules))
	for _, rule := range rules {
		if rule.On != ruleset.FileWrite {
			remaining = append(remaining, rule)
		}
	}
	if len(remaining) == 0 {
		delete(kept, folder)
		return
	}
	kept[folder] = remaining
}

func (s *store) Set(
	ctx context.Context,
	extension string,
	folder string,
	rules []ruleset.Rule,
) error {
	if len(rules) == 0 {
		return s.Clear(ctx, extension, folder)
	}
	if err := admit(rules); err != nil {
		return err
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	kept, err := s.load(ctx, extension)
	if err != nil {
		return err
	}
	if _, known := kept[folder]; !known && len(kept) >= ceiling.MaxDecorationsPerKind {
		return fmt.Errorf("constraint: set %s: %w", extension, ceiling.ErrFull)
	}
	kept[folder] = rules
	return s.store(ctx, extension, kept)
}

func admit(
	rules []ruleset.Rule,
) error {
	for _, rule := range rules {
		if err := validate(rule); err != nil {
			return err
		}
	}
	encoded, err := json.Marshal(rules)
	if err != nil {
		return fmt.Errorf("constraint: encode rules: %w", err)
	}
	if len(encoded) > ceiling.MaxDecorationBytes {
		return fault.Invalid{Reason: "constraints exceed the entry size"}
	}
	return nil
}
