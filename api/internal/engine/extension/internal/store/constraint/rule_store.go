package constraint

import (
	"context"
	"encoding/json"
	"fmt"
	"slices"
	"sync"

	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/model/ceiling"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/model/fault"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/model/quota"
	"github.com/char2cs/crowbar/api/internal/engine/extension/port/store"
)

type ruleStore struct {
	mu      sync.Mutex
	records store.Keyed[Record, string]
}

func newRuleStore(
	records store.Keyed[Record, string],
) *ruleStore {
	return &ruleStore{records: records}
}

func (s *ruleStore) Clear(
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
	if _, known := kept[folder]; !known {
		return nil
	}
	delete(kept, folder)
	return s.store(ctx, extension, kept)
}

func (s *ruleStore) Constraints(
	ctx context.Context,
	extension string,
	folder string,
) (
	rules []Rule,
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

func (s *ruleStore) ByFolder(
	ctx context.Context,
	extension string,
) (
	rules map[string][]Rule,
	err error,
) {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.load(ctx, extension)
}

func (s *ruleStore) DropExtension(
	ctx context.Context,
	extension string,
) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.delete(ctx, extension)
}

func (s *ruleStore) DropFileWrite(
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
	kept map[string][]Rule,
	folder string,
	rules []Rule,
) {
	remaining := make([]Rule, 0, len(rules))
	for _, rule := range rules {
		if rule.On != FileWrite {
			remaining = append(remaining, rule)
		}
	}
	if len(remaining) == 0 {
		delete(kept, folder)
		return
	}
	kept[folder] = remaining
}

func (s *ruleStore) Set(
	ctx context.Context,
	extension string,
	folder string,
	rules []Rule,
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
	held, known := kept[folder]
	if known && slices.Equal(held, rules) {
		return nil
	}
	if !known && len(kept) >= quota.MaxDecorationsPerKind {
		return fmt.Errorf("constraint: set %s: %w", extension, ceiling.ErrFull)
	}
	kept[folder] = rules
	return s.store(ctx, extension, kept)
}

func admit(
	rules []Rule,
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
	if len(encoded) > quota.MaxDecorationBytes {
		return fault.Invalid{Reason: "constraints exceed the entry size"}
	}
	return nil
}

func validate(
	rule Rule,
) error {
	if rule.On != Move && rule.On != FileWrite {
		return fault.Invalid{Reason: "unknown constrained op " + string(rule.On)}
	}
	if rule.Effect != Deny && rule.Effect != Run {
		return fault.Invalid{Reason: "unknown effect " + string(rule.Effect)}
	}
	if rule.Effect == Deny {
		return validateDeny(rule)
	}
	return validateRun(rule)
}

func validateDeny(
	rule Rule,
) error {
	if rule.Reason == "" {
		return fault.Invalid{Reason: "deny needs a reason"}
	}
	if rule.Then != "" {
		return fault.Invalid{Reason: "then is for run only"}
	}
	return nil
}

func validateRun(
	rule Rule,
) error {
	if rule.On != Move {
		return fault.Invalid{Reason: "run applies to move only"}
	}
	if rule.Then == "" {
		return fault.Invalid{Reason: "run needs then"}
	}
	return nil
}

func New(
	records store.Keyed[Record, string],
) Store {
	held := newRuleStore(records)
	return held
}

func (s *ruleStore) load(
	ctx context.Context,
	extension string,
) (
	loaded map[string][]Rule,
	err error,
) {
	record, err := s.records.FindByKey(ctx, extension)
	if err != nil {
		return nil, fmt.Errorf("constraint: find %s: %w", extension, err)
	}
	loaded = map[string][]Rule{}
	if record == nil {
		return loaded, nil
	}
	if err = json.Unmarshal(record.Folders, &loaded); err != nil {
		return nil, fmt.Errorf("constraint: decode %s: %w", extension, err)
	}
	return loaded, nil
}

func (s *ruleStore) store(
	ctx context.Context,
	extension string,
	kept map[string][]Rule,
) error {
	if len(kept) == 0 {
		return s.delete(ctx, extension)
	}
	encoded, err := json.Marshal(kept)
	if err != nil {
		return fmt.Errorf("constraint: encode %s: %w", extension, err)
	}
	if err = s.records.Save(ctx, Record{Extension: extension, Folders: encoded}); err != nil {
		return fmt.Errorf("constraint: save %s: %w", extension, err)
	}
	return nil
}

func (s *ruleStore) delete(
	ctx context.Context,
	extension string,
) error {
	if err := s.records.Delete(ctx, extension); err != nil {
		return fmt.Errorf("constraint: delete %s: %w", extension, err)
	}
	return nil
}
