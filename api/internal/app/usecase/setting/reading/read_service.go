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
		value, readErr := s.read(ctx, decl, settingdeclaration.ScopedSpace(decl, space))
		if readErr != nil {
			return nil, readErr
		}
		entries = append(entries, ExtensionEntry{Extension: id, Setting: registered, Value: value})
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
		value, readErr := s.read(ctx, decl, settingdeclaration.ScopedSpace(decl, space))
		if readErr != nil {
			return nil, readErr
		}
		values = append(values, value)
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
	if stored != nil && !stored.Reset {
		return *stored, nil
	}
	return domainsetting.Value{Key: decl.Key, Space: space, Raw: decl.Fallback, Reset: stored != nil}, nil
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
