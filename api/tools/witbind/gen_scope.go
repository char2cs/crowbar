package witbind

import "slices"

const genUnknownWorld = "world not found"

type genScope struct {
	World   *WitWorld
	Imports []*WitInterface
	Exports []*WitInterface
}

func newGenScope(
	contract *WitContract,
	worldID string,
) (
	scope *genScope,
	err error,
) {
	world, found := contract.World(worldID)
	if !found {
		return nil, &GenError{Subject: worldID, Reason: genUnknownWorld}
	}
	var members []*WitInterface
	for _, iface := range world.Imports {
		members = genWithUses(members, iface)
	}
	for _, iface := range world.Exports {
		members = genUsesOf(members, iface)
	}
	scope = &genScope{World: world, Exports: world.Exports}
	for _, iface := range contract.Interfaces {
		if slices.Contains(members, iface) && !slices.Contains(world.Exports, iface) {
			scope.Imports = append(scope.Imports, iface)
		}
	}
	return scope, nil
}

func genWithUses(
	members []*WitInterface,
	iface *WitInterface,
) []*WitInterface {
	if slices.Contains(members, iface) {
		return members
	}
	return genUsesOf(append(members, iface), iface)
}

func genUsesOf(
	members []*WitInterface,
	iface *WitInterface,
) []*WitInterface {
	for _, use := range iface.Uses {
		members = genWithUses(members, use.From)
	}
	return members
}

func (s *genScope) all() []*WitInterface {
	return append(slices.Clone(s.Imports), s.Exports...)
}
