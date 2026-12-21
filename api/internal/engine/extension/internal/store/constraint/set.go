package constraint

import (
	"context"
	"encoding/json"
	"fmt"

	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/model/ceiling"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/model/fault"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/model/quota"
)

func (s *Store) Set(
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
	if _, known := kept[folder]; !known && len(kept) >= quota.MaxDecorationsPerKind {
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
