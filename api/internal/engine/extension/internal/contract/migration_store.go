package contract

import (
	"context"
	"encoding/json"
	"fmt"
	"sync"

	"github.com/char2cs/crowbar/api/internal/domain"
	"github.com/char2cs/crowbar/api/internal/engine/extension/port/store"
)

type MigrationStore struct {
	mu      sync.Mutex
	records store.Store[MigrationRecord, string]
}

func NewMigrationStore(
	records store.Store[MigrationRecord, string],
) *MigrationStore {
	return &MigrationStore{records: records}
}

func (s *MigrationStore) Put(
	ctx context.Context,
	owner domain.ExtensionID,
	key string,
	value []byte,
) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	kept, err := s.load(ctx, owner)
	if err != nil {
		return err
	}
	kept[key] = value
	encoded, err := json.Marshal(kept)
	if err != nil {
		return fmt.Errorf("handoff: encode %s: %w", owner, err)
	}
	if err = s.records.Save(ctx, MigrationRecord{Extension: owner.String(), Entries: encoded}); err != nil {
		return fmt.Errorf("handoff: save %s: %w", owner, err)
	}
	return nil
}

func (s *MigrationStore) Read(
	ctx context.Context,
	owner domain.ExtensionID,
) (
	kept map[string][]byte,
	err error,
) {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.load(ctx, owner)
}

func (s *MigrationStore) Discard(
	ctx context.Context,
	owner domain.ExtensionID,
) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	if err := s.records.Delete(ctx, owner.String()); err != nil {
		return fmt.Errorf("handoff: delete %s: %w", owner, err)
	}
	return nil
}

func (s *MigrationStore) load(
	ctx context.Context,
	owner domain.ExtensionID,
) (
	kept map[string][]byte,
	err error,
) {
	record, err := s.records.FindByKey(ctx, owner.String())
	if err != nil {
		return nil, fmt.Errorf("handoff: find %s: %w", owner, err)
	}
	kept = map[string][]byte{}
	if record == nil {
		return kept, nil
	}
	if err = json.Unmarshal(record.Entries, &kept); err != nil {
		return nil, fmt.Errorf("handoff: decode %s: %w", owner, err)
	}
	return kept, nil
}
