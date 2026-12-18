package resolve

import (
	"fmt"

	contractpkg "github.com/char2cs/crowbar/api/tools/witbind/internal/contract"
	"github.com/char2cs/crowbar/api/tools/witbind/internal/ident"
	"github.com/char2cs/crowbar/api/tools/witbind/internal/model"
	"github.com/char2cs/crowbar/api/tools/witbind/internal/order"
)

const (
	witUnknownInterface = "interface not found"
	witUnknownUse       = "interface %s has no type %q"
)

type resolver struct {
	contract *contractpkg.Contract
	scopes   map[*model.Interface]map[string]*model.Type
	active   map[*model.Interface]bool
}

func Resolve(contract *contractpkg.Contract) error {
	resolver := &resolver{
		contract: contract,
		scopes:   make(map[*model.Interface]map[string]*model.Type),
		active:   make(map[*model.Interface]bool),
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

func (r *resolver) scope(iface *model.Interface) (
	names map[string]*model.Type,
	err error,
) {
	if resolved, done := r.scopes[iface]; done {
		return resolved, nil
	}
	if r.active[iface] {
		return nil, &contractpkg.ResolveError{Subject: iface.ID, Reason: order.Cycle}
	}
	r.active[iface] = true
	defer delete(r.active, iface)
	names = make(map[string]*model.Type, len(iface.Types))
	for _, definition := range iface.Types {
		names[definition.Name] = definition
	}
	if err = r.bindUses(iface, names); err != nil {
		return nil, err
	}
	scope := &typeScope{interfaceID: iface.ID, names: names}
	if err = scope.resolveInterface(iface); err != nil {
		return nil, err
	}
	r.scopes[iface] = names
	return names, nil
}

func (r *resolver) bindUses(
	iface *model.Interface,
	names map[string]*model.Type,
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
			return &contractpkg.ResolveError{Subject: iface.ID, Reason: fmt.Sprintf(witUnknownUse, target.ID, use.Name)}
		}
		use.From = target
		names[UseName(*use)] = imported
	}
	return nil
}

func UseName(use model.Use) string {
	if use.Alias != "" {
		return use.Alias
	}
	return use.Name
}

func (r *resolver) target(
	from *model.Package,
	ref ident.InterfaceRef,
) (
	*model.Interface,
	error,
) {
	id := witRefID(from.ID, ref)
	iface, found := r.contract.Interface(id)
	if !found {
		return nil, &contractpkg.ResolveError{Subject: id, Reason: witUnknownInterface}
	}
	return iface, nil
}

func (r *resolver) resolveWorlds(pkg *model.Package) (err error) {
	for _, world := range pkg.Worlds {
		if world.Imports, err = r.targets(pkg, world.ImportRefs); err != nil {
			return err
		}
		if world.Exports, err = r.targets(pkg, world.ExportRefs); err != nil {
			return err
		}
	}
	return nil
}

func (r *resolver) targets(
	from *model.Package,
	refs []ident.InterfaceRef,
) (
	interfaces []*model.Interface,
	err error,
) {
	for _, ref := range refs {
		var target *model.Interface
		if target, err = r.target(from, ref); err != nil {
			return nil, err
		}
		interfaces = append(interfaces, target)
	}
	return interfaces, nil
}

func witRefID(
	from ident.PackageID,
	ref ident.InterfaceRef,
) string {
	if ref.Namespace == "" {
		return from.Qualify(ref.Name)
	}
	remote := ident.PackageID{Namespace: ref.Namespace, Name: ref.Package, Version: ref.Version}
	return remote.Qualify(ref.Name)
}
