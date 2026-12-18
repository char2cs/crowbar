package constraint

import (
	"context"
	"encoding/json"
	"fmt"

	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/store/constraint/ruleset"
)

type folders map[string][]ruleset.Rule

func (s *store) load(
	ctx context.Context,
	extension string,
) (
	loaded folders,
	err error,
) {
	record, err := s.records.FindByKey(ctx, extension)
	if err != nil {
		return nil, fmt.Errorf("constraint: find %s: %w", extension, err)
	}
	loaded = folders{}
	if record == nil {
		return loaded, nil
	}
	if err = json.Unmarshal(record.Folders, &loaded); err != nil {
		return nil, fmt.Errorf("constraint: decode %s: %w", extension, err)
	}
	return loaded, nil
}

func (s *store) store(
	ctx context.Context,
	extension string,
	kept folders,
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

func (s *store) delete(
	ctx context.Context,
	extension string,
) error {
	if err := s.records.Delete(ctx, extension); err != nil {
		return fmt.Errorf("constraint: delete %s: %w", extension, err)
	}
	return nil
}
