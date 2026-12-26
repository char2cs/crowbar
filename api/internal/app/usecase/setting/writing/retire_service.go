package writing

import (
	"context"
	"fmt"
	"slices"

	"github.com/char2cs/crowbar/api/internal/domain/extension"
	domainsetting "github.com/char2cs/crowbar/api/internal/domain/setting"
)

const retireFailure = "setting: retire of %s: %w"

type retireService struct {
	store Store
}

func (s *retireService) Retire(
	ctx context.Context,
	id extension.ID,
	dropped []domainsetting.Key,
	retyped []domainsetting.Key,
) error {
	if err := s.mark(ctx, id, retyped); err != nil {
		return fmt.Errorf(retireFailure, id, err)
	}
	for _, key := range dropped {
		if err := s.store.Delete(ctx, key); err != nil {
			return fmt.Errorf(retireFailure, id, err)
		}
	}
	return nil
}

func (s *retireService) mark(
	ctx context.Context,
	id extension.ID,
	retyped []domainsetting.Key,
) error {
	if len(retyped) == 0 {
		return nil
	}
	stored, err := s.store.ListByPrefix(ctx, id)
	if err != nil {
		return err
	}
	for _, value := range stored {
		if !slices.Contains(retyped, value.Key) {
			continue
		}
		marker := domainsetting.Value{Key: value.Key, Space: value.Space, Reset: true}
		if err := s.store.Set(ctx, marker); err != nil {
			return err
		}
	}
	return nil
}

func NewRetirer(
	store Store,
) Retirer {
	return &retireService{store: store}
}
