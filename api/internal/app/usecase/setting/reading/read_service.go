package reading

import (
	"context"
	"fmt"

	"github.com/char2cs/crowbar/api/internal/app/model/settingdeclaration"
	"github.com/char2cs/crowbar/api/internal/domain/extension"
	domainsetting "github.com/char2cs/crowbar/api/internal/domain/setting"
)

type readService struct {
	store        Store
	installed    Installations
	declarations Declarations
	core         []settingdeclaration.Declaration
	resolver     settingdeclaration.Resolver
}

func (s *readService) Get(
	ctx context.Context,
	key string,
	space string,
) (
	value domainsetting.Value,
	err error,
) {
	decl, err := s.resolver.Resolve(key)
	if err != nil {
		return domainsetting.Value{}, err
	}
	return s.read(ctx, decl, space)
}

func (s *readService) ListCore(
	ctx context.Context,
	space string,
) (
	values []domainsetting.Value,
	err error,
) {
	return s.list(ctx, s.core, space)
}

func (s *readService) ListInstalled(
	ctx context.Context,
	space string,
) (
	entries []ExtensionEntry,
	err error,
) {
	for _, id := range s.installed.Installed() {
		own, entryErr := s.installedEntries(ctx, id, space)
		if entryErr != nil {
			return nil, entryErr
		}
		entries = append(entries, own...)
	}
	return entries, nil
}

func (s *readService) installedEntries(
	ctx context.Context,
	id extension.ID,
	space string,
) (
	entries []ExtensionEntry,
	err error,
) {
	for _, registered := range s.declarations.Settings(id) {
		decl, declErr := settingdeclaration.FromRegistry(id, registered)
		if declErr != nil {
			return nil, declErr
		}
		values, readErr := s.listed(ctx, decl, space)
		if readErr != nil {
			return nil, readErr
		}
		for _, value := range values {
			entries = append(entries, ExtensionEntry{Extension: id, Setting: registered, Value: value})
		}
	}
	return entries, nil
}

func (s *readService) list(
	ctx context.Context,
	decls []settingdeclaration.Declaration,
	space string,
) (
	values []domainsetting.Value,
	err error,
) {
	values = make([]domainsetting.Value, 0, len(decls))
	for _, decl := range decls {
		listed, readErr := s.listed(ctx, decl, space)
		if readErr != nil {
			return nil, readErr
		}
		values = append(values, listed...)
	}
	return values, nil
}

func (s *readService) listed(
	ctx context.Context,
	decl settingdeclaration.Declaration,
	space string,
) (
	values []domainsetting.Value,
	err error,
) {
	if decl.Scope == domainsetting.ScopeSpace && space == "" {
		return s.everySpace(ctx, decl)
	}
	value, err := s.read(ctx, decl, settingdeclaration.ScopedSpace(decl, space))
	if err != nil {
		return nil, err
	}
	return []domainsetting.Value{value}, nil
}

func (s *readService) everySpace(
	ctx context.Context,
	decl settingdeclaration.Declaration,
) (
	values []domainsetting.Value,
	err error,
) {
	stored, err := s.store.ListByPrefix(ctx, extension.ID(decl.Key.Prefix()))
	if err != nil {
		return nil, fmt.Errorf("setting %s: list: %w", decl.Key, err)
	}
	for _, value := range stored {
		if value.Key != decl.Key || value.Space == "" {
			continue
		}
		values = append(values, effective(decl, value.Space, &value))
	}
	return values, nil
}

func (s *readService) read(
	ctx context.Context,
	decl settingdeclaration.Declaration,
	space string,
) (
	value domainsetting.Value,
	err error,
) {
	if err := settingdeclaration.CheckSpace(decl, space); err != nil {
		return domainsetting.Value{}, err
	}
	stored, err := s.store.Get(ctx, decl.Key, space)
	if err != nil {
		return domainsetting.Value{}, fmt.Errorf("setting %s: read: %w", decl.Key, err)
	}
	return effective(decl, space, stored), nil
}

func effective(
	decl settingdeclaration.Declaration,
	space string,
	stored *domainsetting.Value,
) domainsetting.Value {
	if stored != nil && !stored.Reset {
		return *stored
	}
	return domainsetting.Value{Key: decl.Key, Space: space, Raw: decl.Fallback, Reset: stored != nil}
}

func New(
	store Store,
	installed Installations,
	declarations Declarations,
	core []settingdeclaration.Declaration,
) Reader {
	return &readService{
		store:        store,
		installed:    installed,
		declarations: declarations,
		core:         core,
		resolver:     settingdeclaration.Resolver{Core: core, Source: declarations},
	}
}
