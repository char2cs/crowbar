package collect

import (
	"slices"

	"github.com/char2cs/crowbar/api/tools/witbind/internal/gen/spec"
	"github.com/char2cs/crowbar/api/tools/witbind/internal/wit/contract"
	contractpkg "github.com/char2cs/crowbar/api/tools/witbind/internal/wit/contract"
	"github.com/char2cs/crowbar/api/tools/witbind/internal/wit/model"
)

const genUnknownWorld = "world not found"

type Scope struct {
	World   *contract.World
	Imports []*model.Interface
	Exports []*model.Interface
}

func NewScope(
	contract *contractpkg.Contract,
	worldID string,
) (
	scope *Scope,
	err error,
) {
	world, found := contract.World(worldID)
	if !found {
		return nil, &spec.Error{Subject: worldID, Reason: genUnknownWorld}
	}
	var members []*model.Interface
	for _, iface := range world.Imports {
		members = genWithUses(members, iface)
	}
	for _, iface := range world.Exports {
		members = genUsesOf(members, iface)
	}
	scope = &Scope{World: world, Exports: world.Exports}
	for _, iface := range contract.Interfaces {
		if slices.Contains(members, iface) && !slices.Contains(world.Exports, iface) {
			scope.Imports = append(scope.Imports, iface)
		}
	}
	return scope, nil
}

func genWithUses(
	members []*model.Interface,
	iface *model.Interface,
) []*model.Interface {
	if slices.Contains(members, iface) {
		return members
	}
	return genUsesOf(append(members, iface), iface)
}

func genUsesOf(
	members []*model.Interface,
	iface *model.Interface,
) []*model.Interface {
	for _, use := range iface.Uses {
		members = genWithUses(members, use.From)
	}
	return members
}

func (s *Scope) All() []*model.Interface {
	return append(slices.Clone(s.Imports), s.Exports...)
}
