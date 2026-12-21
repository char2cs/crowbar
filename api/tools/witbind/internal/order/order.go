package order

import (
	contractpkg "github.com/char2cs/crowbar/api/tools/witbind/internal/contract"
	"github.com/char2cs/crowbar/api/tools/witbind/internal/model"
)

const Cycle = "dependency cycle"

func Order(contract *contractpkg.Contract) error {
	for _, pkg := range contract.Packages {
		if err := orderWitPackage(pkg); err != nil {
			return err
		}
	}
	packages, cyclic := witOrder(contract.Packages, witPackageDeps)
	if cyclic {
		return &contractpkg.ResolveError{Subject: contract.Root.ID.String(), Reason: Cycle}
	}
	contract.Packages = packages
	contract.Interfaces = nil
	for _, pkg := range packages {
		contract.Interfaces = append(contract.Interfaces, pkg.Interfaces...)
	}
	return nil
}

func orderWitPackage(pkg *model.Package) error {
	for _, iface := range pkg.Interfaces {
		types, cyclic := witOrder(iface.Types, func(t *model.Type) []*model.Type {
			return witTypeDeps(iface, t)
		})
		if cyclic {
			return &contractpkg.ResolveError{Subject: iface.ID, Reason: Cycle}
		}
		iface.Types = types
	}
	interfaces, cyclic := witOrder(pkg.Interfaces, witInterfaceDeps)
	if cyclic {
		return &contractpkg.ResolveError{Subject: pkg.ID.String(), Reason: Cycle}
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

func witPackageDeps(pkg *model.Package) (deps []*model.Package) {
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
		if iface.Package != pkg {
			deps = append(deps, iface.Package)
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
	case model.KindAlias, model.KindList, model.KindOption, model.KindOwn, model.KindBorrow:
		return []*model.Type{t.Elem}
	case model.KindResult:
		return []*model.Type{t.Ok, t.Err}
	case model.KindTuple:
		return t.Elems
	case model.KindRecord:
		for _, field := range t.Fields {
			children = append(children, field.Type)
		}
	case model.KindVariant:
		for _, current := range t.Cases {
			children = append(children, current.Payload)
		}
	case model.KindPrimitive, model.KindNamed, model.KindEnum, model.KindFlags, model.KindResource:
		return nil
	}
	return children
}
