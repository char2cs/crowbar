package writing

import (
	"context"
	"fmt"

	"github.com/char2cs/crowbar/api/internal/app/model/settingdeclaration"
	domainsetting "github.com/char2cs/crowbar/api/internal/domain/setting"
)

type writeService struct {
	store    Store
	resolver settingdeclaration.Resolver
}

func (s *writeService) Set(
	ctx context.Context,
	key string,
	space string,
	raw string,
) error {
	decl, err := s.resolver.Resolve(key)
	if err != nil {
		return err
	}
	return s.write(ctx, decl, space, raw)
}

func (s *writeService) Reset(
	ctx context.Context,
	key string,
	space string,
) error {
	decl, err := s.resolver.Resolve(key)
	if err != nil {
		return err
	}
	if err := settingdeclaration.CheckSpace(decl, space); err != nil {
		return err
	}
	if decl.Scope == domainsetting.ScopeSpace {
		return s.write(ctx, decl, space, decl.Fallback)
	}
	if err := s.store.Delete(ctx, decl.Key); err != nil {
		return fmt.Errorf("setting %s: reset: %w", decl.Key, err)
	}
	return nil
}

func (s *writeService) write(
	ctx context.Context,
	decl settingdeclaration.Declaration,
	space string,
	raw string,
) error {
	if err := settingdeclaration.CheckSpace(decl, space); err != nil {
		return err
	}
	value := domainsetting.Value{Key: decl.Key, Space: space, Raw: raw}
	if err := value.Check(decl.Kind); err != nil {
		return fmt.Errorf("setting %s: set: %w", decl.Key, err)
	}
	if err := s.store.Set(ctx, value); err != nil {
		return fmt.Errorf("setting %s: set: %w", decl.Key, err)
	}
	return nil
}

func New(
	store Store,
	resolver settingdeclaration.Resolver,
) Writer {
	return &writeService{store: store, resolver: resolver}
}
