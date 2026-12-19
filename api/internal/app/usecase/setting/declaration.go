package setting

import (
	"fmt"

	"github.com/char2cs/crowbar/api/internal/domain/extension"
	"github.com/char2cs/crowbar/api/internal/domain/problem"
	domainsetting "github.com/char2cs/crowbar/api/internal/domain/setting"
	"github.com/char2cs/crowbar/api/internal/engine/extension/registry"
)

type declaration struct {
	key      domainsetting.Key
	kind     domainsetting.Type
	scope    domainsetting.Scope
	fallback string
}

func newDeclaration(
	key domainsetting.Key,
	kind string,
	scope string,
	fallback any,
) (
	decl declaration,
	err error,
) {
	parsedKind, err := domainsetting.ParseType(kind)
	if err != nil {
		return declaration{}, fmt.Errorf("setting %s: %w", key, err)
	}
	parsedScope, err := domainsetting.ParseScope(scope)
	if err != nil {
		return declaration{}, fmt.Errorf("setting %s: %w", key, err)
	}
	raw := defaultRaw(fallback)
	if err := (domainsetting.Value{Key: key, Raw: raw}).Check(parsedKind); err != nil {
		return declaration{}, fmt.Errorf("setting %s: default: %w", key, err)
	}
	return declaration{key: key, kind: parsedKind, scope: parsedScope, fallback: raw}, nil
}

func fromRegistry(
	id extension.ID,
	setting registry.Setting,
) (
	decl declaration,
	err error,
) {
	key, err := domainsetting.ParseKey(setting.Key)
	if err != nil {
		return declaration{}, fmt.Errorf("setting declared by %s: %w", id, err)
	}
	if !key.OwnedBy(id) {
		return declaration{}, problem.New(
			problem.InvalidArgument,
			fmt.Sprintf("setting key %s must start with %s.", key, id),
		)
	}
	return newDeclaration(key, setting.Type, setting.Scope, setting.Default)
}

func defaultRaw(
	fallback any,
) string {
	if fallback == nil {
		return ""
	}
	return fmt.Sprint(fallback)
}
