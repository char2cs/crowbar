package order

import (
	"github.com/char2cs/crowbar/api/tools/witbind/internal/wit/contract"
	"github.com/char2cs/crowbar/api/tools/witbind/internal/wit/fault"
	"github.com/char2cs/crowbar/api/tools/witbind/internal/wit/ident"
	"github.com/char2cs/crowbar/api/tools/witbind/internal/wit/kind"
	"github.com/char2cs/crowbar/api/tools/witbind/internal/wit/model"
)

const Cycle = "dependency cycle"

func Order(loaded *contract.Contract) error {
	for _, pkg := range loaded.Packages {
		if err := orderWitPackage(pkg); err != nil {
			return err
		}
	}
	byID := make(map[ident.PackageID]*contract.Package, len(loaded.Packages))
	for _, pkg := range loaded.Packages {
		byID[pkg.ID] = pkg
	}
	packages, cyclic := witOrder(loaded.Packages, func(pkg *contract.Package) []*contract.Package {
		return witPackageDeps(pkg, byID)
	})
	if cyclic {
		return &fault.ResolveError{Subject: loaded.Root.ID.String(), Reason: Cycle}
	}
	loaded.Packages = packages
	loaded.Interfaces = nil
	for _, pkg := range packages {
		loaded.Interfaces = append(loaded.Interfaces, pkg.Interfaces...)
	}
	return nil
}

func orderWitPackage(pkg *contract.Package) error {
	for _, iface := range pkg.Interfaces {
		types, cyclic := witOrder(iface.Types, func(t *model.Type) []*model.Type {
			return witTypeDeps(iface, t)
		})
		if cyclic {
			return &fault.ResolveError{Subject: iface.ID, Reason: Cycle}
		}
		iface.Types = types
	}
	interfaces, cyclic := witOrder(pkg.Interfaces, witInterfaceDeps)
	if cyclic {
		return &fault.ResolveError{Subject: pkg.ID.String(), Reason: Cycle}
	}
	pkg.Interfaces = interfaces
	return nil
}

func witInterfaceDeps(iface *model.Interface) (deps []*model.Interface) {
	for _, use := range iface.Uses {
		deps = append(deps, use.From)
	}
	return deps
}

func witPackageDeps(
	pkg *contract.Package,
	byID map[ident.PackageID]*contract.Package,
) (deps []*contract.Package) {
	var used []*model.Interface
	for _, iface := range pkg.Interfaces {
		for _, use := range iface.Uses {
			used = append(used, use.From)
		}
	}
	for _, world := range pkg.Worlds {
		used = append(used, world.Imports...)
		used = append(used, world.Exports...)
	}
	for _, iface := range used {
		if iface.Package != pkg.ID {
			deps = append(deps, byID[iface.Package])
		}
	}
	return deps
}

func witTypeDeps(
	owner *model.Interface,
	definition *model.Type,
) (deps []*model.Type) {
	for _, child := range witChildren(definition) {
		deps = append(deps, witLocalRefs(owner, child)...)
	}
	return deps
}

func witLocalRefs(
	owner *model.Interface,
	t *model.Type,
) (refs []*model.Type) {
	if t == nil {
		return nil
	}
	if t.Interface == owner {
		return []*model.Type{t}
	}
	if t.Interface != nil {
		return nil
	}
	for _, child := range witChildren(t) {
		refs = append(refs, witLocalRefs(owner, child)...)
	}
	return refs
}

func witChildren(t *model.Type) (children []*model.Type) {
	switch t.Kind {
	case kind.Alias, kind.List, kind.Option, kind.Own, kind.Borrow:
		return []*model.Type{t.Elem}
	case kind.Result:
		return []*model.Type{t.Ok, t.Err}
	case kind.Tuple:
		return t.Elems
	case kind.Record:
		for _, field := range t.Fields {
			children = append(children, field.Type)
		}
	case kind.Variant:
		for _, current := range t.Cases {
			children = append(children, current.Payload)
		}
	case kind.Primitive, kind.Named, kind.Enum, kind.Flags, kind.Resource:
		return nil
	}
	return children
}
