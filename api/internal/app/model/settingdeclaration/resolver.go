package settingdeclaration

import (
	"fmt"

	"github.com/char2cs/crowbar/api/internal/domain/extension"
	"github.com/char2cs/crowbar/api/internal/domain/problem"
	domainsetting "github.com/char2cs/crowbar/api/internal/domain/setting"
)

type Resolver struct {
	Core   []Declaration
	Source Settings
}

func (r Resolver) Resolve(
	raw string,
) (
	decl Declaration,
	err error,
) {
	key, err := domainsetting.ParseKey(raw)
	if err != nil {
		return Declaration{}, err
	}
	if found, ok := Find(r.Core, key); ok {
		return found, nil
	}
	decls, err := r.Extension(extension.ID(key.Prefix()))
	if err != nil {
		return Declaration{}, err
	}
	if found, ok := Find(decls, key); ok {
		return found, nil
	}
	return Declaration{}, problem.New(problem.NotFound, fmt.Sprintf("setting %s is not declared", key))
}

func (r Resolver) Extension(
	id extension.ID,
) (
	decls []Declaration,
	err error,
) {
	registered := r.Source.Settings(id)
	decls = make([]Declaration, 0, len(registered))
	for _, setting := range registered {
		decl, convertErr := FromRegistry(id, setting)
		if convertErr != nil {
			return nil, convertErr
		}
		decls = append(decls, decl)
	}
	return decls, nil
}
