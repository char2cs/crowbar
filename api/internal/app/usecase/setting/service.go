package setting

import (
	"context"
	"fmt"
	"slices"

	"github.com/char2cs/crowbar/api/internal/domain"
	"github.com/char2cs/crowbar/api/internal/domain/problem"
	domainsetting "github.com/char2cs/crowbar/api/internal/domain/setting"
)

type service struct {
	store        Store
	declarations Declarations
	core         []declaration
}

func (s service) Get(
	ctx context.Context,
	key string,
	space string,
) (
	value domainsetting.Value,
	err error,
) {
	decl, err := s.resolve(key)
	if err != nil {
		return domainsetting.Value{}, err
	}
	return s.read(ctx, decl, space)
}

func (s service) ListCore(
	ctx context.Context,
	space string,
) (
	values []domainsetting.Value,
	err error,
) {
	return s.list(ctx, s.core, space)
}

func (s service) ListInstalled(
	ctx context.Context,
	space string,
) (
	entries []ExtensionEntry,
	err error,
) {
	for _, id := range s.declarations.Installed() {
		own, entryErr := s.installedEntries(ctx, id, space)
		if entryErr != nil {
			return nil, entryErr
		}
		entries = append(entries, own...)
	}
	return entries, nil
}

func (s service) installedEntries(
	ctx context.Context,
	id domain.ExtensionID,
	space string,
) (
	entries []ExtensionEntry,
	err error,
) {
	for _, registered := range s.declarations.Settings(id) {
		decl, declErr := fromRegistry(id, registered)
		if declErr != nil {
			return nil, declErr
		}
		value, readErr := s.read(ctx, decl, scopedSpace(decl, space))
		if readErr != nil {
			return nil, readErr
		}
		entries = append(entries, ExtensionEntry{Extension: id, Setting: registered, Value: value})
	}
	return entries, nil
}

func (s service) Set(
	ctx context.Context,
	key string,
	space string,
	raw string,
) error {
	decl, err := s.resolve(key)
	if err != nil {
		return err
	}
	return s.write(ctx, decl, space, raw)
}

func (s service) Reset(
	ctx context.Context,
	key string,
	space string,
) error {
	decl, err := s.resolve(key)
	if err != nil {
		return err
	}
	if err := checkSpace(decl, space); err != nil {
		return err
	}
	if decl.scope == domainsetting.ScopeSpace {
		return s.write(ctx, decl, space, decl.fallback)
	}
	if err := s.store.Delete(ctx, decl.key); err != nil {
		return fmt.Errorf("setting %s: reset: %w", decl.key, err)
	}
	return nil
}

func (s service) resolve(
	raw string,
) (
	decl declaration,
	err error,
) {
	key, err := domainsetting.ParseKey(raw)
	if err != nil {
		return declaration{}, err
	}
	if found, ok := findDeclaration(s.core, key); ok {
		return found, nil
	}
	decls, err := s.extensionDeclarations(domain.ExtensionID(key.Prefix()))
	if err != nil {
		return declaration{}, err
	}
	if found, ok := findDeclaration(decls, key); ok {
		return found, nil
	}
	return declaration{}, problem.New(problem.NotFound, fmt.Sprintf("setting %s is not declared", key))
}

func (s service) extensionDeclarations(
	id domain.ExtensionID,
) (
	decls []declaration,
	err error,
) {
	registered := s.declarations.Settings(id)
	decls = make([]declaration, 0, len(registered))
	for _, setting := range registered {
		decl, convertErr := fromRegistry(id, setting)
		if convertErr != nil {
			return nil, convertErr
		}
		decls = append(decls, decl)
	}
	return decls, nil
}

func (s service) list(
	ctx context.Context,
	decls []declaration,
	space string,
) (
	values []domainsetting.Value,
	err error,
) {
	values = make([]domainsetting.Value, 0, len(decls))
	for _, decl := range decls {
		value, readErr := s.read(ctx, decl, scopedSpace(decl, space))
		if readErr != nil {
			return nil, readErr
		}
		values = append(values, value)
	}
	return values, nil
}

func (s service) read(
	ctx context.Context,
	decl declaration,
	space string,
) (
	value domainsetting.Value,
	err error,
) {
	if err := checkSpace(decl, space); err != nil {
		return domainsetting.Value{}, err
	}
	stored, err := s.store.Get(ctx, decl.key, space)
	if err != nil {
		return domainsetting.Value{}, fmt.Errorf("setting %s: read: %w", decl.key, err)
	}
	if stored != nil {
		return *stored, nil
	}
	return domainsetting.Value{Key: decl.key, Space: space, Raw: decl.fallback}, nil
}

func (s service) write(
	ctx context.Context,
	decl declaration,
	space string,
	raw string,
) error {
	if err := checkSpace(decl, space); err != nil {
		return err
	}
	value := domainsetting.Value{Key: decl.key, Space: space, Raw: raw}
	if err := value.Check(decl.kind); err != nil {
		return fmt.Errorf("setting %s: set: %w", decl.key, err)
	}
	if err := s.store.Set(ctx, value); err != nil {
		return fmt.Errorf("setting %s: set: %w", decl.key, err)
	}
	return nil
}

func findDeclaration(
	decls []declaration,
	key domainsetting.Key,
) (
	found declaration,
	ok bool,
) {
	index := slices.IndexFunc(decls, func(candidate declaration) bool {
		return candidate.key == key
	})
	if index < 0 {
		return declaration{}, false
	}
	return decls[index], true
}

func checkSpace(
	decl declaration,
	space string,
) error {
	if decl.scope == domainsetting.ScopeGlobal && space != "" {
		return problem.New(problem.InvalidArgument, fmt.Sprintf("setting %s is global and takes no Space", decl.key))
	}
	if decl.scope == domainsetting.ScopeSpace && space == "" {
		return problem.New(problem.InvalidArgument, fmt.Sprintf("setting %s is per Space; name the Space", decl.key))
	}
	return nil
}

func scopedSpace(
	decl declaration,
	space string,
) string {
	if decl.scope == domainsetting.ScopeGlobal {
		return ""
	}
	return space
}
