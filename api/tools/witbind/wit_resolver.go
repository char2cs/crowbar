package main

import "fmt"

const (
	witUnknownInterface = "interface not found"
	witUnknownUse       = "interface %s has no type %q"
)

type witResolver struct {
	contract *WitContract
	scopes   map[*WitInterface]map[string]*WitType
	active   map[*WitInterface]bool
}

func resolveWit(contract *WitContract) error {
	resolver := &witResolver{
		contract: contract,
		scopes:   make(map[*WitInterface]map[string]*WitType),
		active:   make(map[*WitInterface]bool),
	}
	for _, iface := range contract.Interfaces {
		if _, err := resolver.scope(iface); err != nil {
			return err
		}
	}
	for _, pkg := range contract.Packages {
		if err := resolver.resolveWorlds(pkg); err != nil {
			return err
		}
	}
	return nil
}

func (r *witResolver) scope(iface *WitInterface) (
	names map[string]*WitType,
	err error,
) {
	if resolved, done := r.scopes[iface]; done {
		return resolved, nil
	}
	if r.active[iface] {
		return nil, &WitResolveError{Subject: iface.ID, Reason: witCycle}
	}
	r.active[iface] = true
	defer delete(r.active, iface)
	names = make(map[string]*WitType, len(iface.Types))
	for _, definition := range iface.Types {
		names[definition.Name] = definition
	}
	if err = r.bindUses(iface, names); err != nil {
		return nil, err
	}
	scope := &witScope{interfaceID: iface.ID, names: names}
	if err = scope.resolveInterface(iface); err != nil {
		return nil, err
	}
	r.scopes[iface] = names
	return names, nil
}

func (r *witResolver) bindUses(
	iface *WitInterface,
	names map[string]*WitType,
) error {
	for i := range iface.Uses {
		use := &iface.Uses[i]
		target, err := r.target(iface.Package, use.Ref)
		if err != nil {
			return err
		}
		exported, err := r.scope(target)
		if err != nil {
			return err
		}
		imported, found := exported[use.Name]
		if !found {
			return &WitResolveError{Subject: iface.ID, Reason: fmt.Sprintf(witUnknownUse, target.ID, use.Name)}
		}
		use.From = target
		names[useName(*use)] = imported
	}
	return nil
}

func useName(use WitUse) string {
	if use.Alias != "" {
		return use.Alias
	}
	return use.Name
}

func (r *witResolver) target(
	from WitPackageID,
	ref WitInterfaceRef,
) (
	*WitInterface,
	error,
) {
	id := witRefID(from, ref)
	iface, found := r.contract.Interface(id)
	if !found {
		return nil, &WitResolveError{Subject: id, Reason: witUnknownInterface}
	}
	return iface, nil
}

func (r *witResolver) resolveWorlds(pkg *WitPackage) (err error) {
	for _, world := range pkg.Worlds {
		if world.Imports, err = r.targets(pkg.ID, world.ImportRefs); err != nil {
			return err
		}
		if world.Exports, err = r.targets(pkg.ID, world.ExportRefs); err != nil {
			return err
		}
	}
	return nil
}

func (r *witResolver) targets(
	from WitPackageID,
	refs []WitInterfaceRef,
) (
	interfaces []*WitInterface,
	err error,
) {
	for _, ref := range refs {
		var target *WitInterface
		if target, err = r.target(from, ref); err != nil {
			return nil, err
		}
		interfaces = append(interfaces, target)
	}
	return interfaces, nil
}

func witRefID(
	from WitPackageID,
	ref WitInterfaceRef,
) string {
	if ref.Namespace == "" {
		return from.Qualify(ref.Name)
	}
	remote := WitPackageID{Namespace: ref.Namespace, Name: ref.Package, Version: ref.Version}
	return remote.Qualify(ref.Name)
}
