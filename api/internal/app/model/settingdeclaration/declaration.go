package settingdeclaration

import (
	"fmt"

	"github.com/char2cs/crowbar/api/internal/domain/extension"
	"github.com/char2cs/crowbar/api/internal/domain/problem"
	domainsetting "github.com/char2cs/crowbar/api/internal/domain/setting"
	"github.com/char2cs/crowbar/api/internal/engine/extension/registry"
)

type Declaration struct {
	Key      domainsetting.Key
	Kind     domainsetting.Type
	Scope    domainsetting.Scope
	Fallback string
}

func New(
	key domainsetting.Key,
	kind string,
	scope string,
	fallback any,
) (
	decl Declaration,
	err error,
) {
	parsedKind, err := domainsetting.ParseType(kind)
	if err != nil {
		return Declaration{}, fmt.Errorf("setting %s: %w", key, err)
	}
	parsedScope, err := domainsetting.ParseScope(scope)
	if err != nil {
		return Declaration{}, fmt.Errorf("setting %s: %w", key, err)
	}
	raw := defaultRaw(fallback)
	if err := (domainsetting.Value{Key: key, Raw: raw}).Check(parsedKind); err != nil {
		return Declaration{}, fmt.Errorf("setting %s: default: %w", key, err)
	}
	return Declaration{Key: key, Kind: parsedKind, Scope: parsedScope, Fallback: raw}, nil
}

func FromRegistry(
	id extension.ID,
	setting registry.Setting,
) (
	decl Declaration,
	err error,
) {
	key, err := domainsetting.ParseKey(setting.Key)
	if err != nil {
		return Declaration{}, fmt.Errorf("setting declared by %s: %w", id, err)
	}
	if !key.OwnedBy(id) {
		return Declaration{}, problem.New(
			problem.InvalidArgument,
			fmt.Sprintf("setting key %s must start with %s.", key, id),
		)
	}
	return New(key, setting.Type, setting.Scope, setting.Default)
}

func defaultRaw(
	fallback any,
) string {
	if fallback == nil {
		return ""
	}
	return fmt.Sprint(fallback)
}
