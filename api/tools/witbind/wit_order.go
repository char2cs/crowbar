package witbind

const witCycle = "dependency cycle"

func orderWit(contract *WitContract) error {
	for _, pkg := range contract.Packages {
		if err := orderWitPackage(pkg); err != nil {
			return err
		}
	}
	packages, cyclic := witOrder(contract.Packages, witPackageDeps)
	if cyclic {
		return &WitResolveError{Subject: contract.Root.ID.String(), Reason: witCycle}
	}
	contract.Packages = packages
	contract.Interfaces = nil
	for _, pkg := range packages {
		contract.Interfaces = append(contract.Interfaces, pkg.Interfaces...)
	}
	return nil
}

func orderWitPackage(pkg *WitPackage) error {
	for _, iface := range pkg.Interfaces {
		types, cyclic := witOrder(iface.Types, func(t *WitType) []*WitType {
			return witTypeDeps(iface, t)
		})
		if cyclic {
			return &WitResolveError{Subject: iface.ID, Reason: witCycle}
		}
		iface.Types = types
	}
	interfaces, cyclic := witOrder(pkg.Interfaces, witInterfaceDeps)
	if cyclic {
		return &WitResolveError{Subject: pkg.ID.String(), Reason: witCycle}
	}
	pkg.Interfaces = interfaces
	return nil
}

func witInterfaceDeps(iface *WitInterface) (deps []*WitInterface) {
	for _, use := range iface.Uses {
		deps = append(deps, use.From)
	}
	return deps
}

func witPackageDeps(pkg *WitPackage) (deps []*WitPackage) {
	var used []*WitInterface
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
	owner *WitInterface,
	definition *WitType,
) (deps []*WitType) {
	for _, child := range witChildren(definition) {
		deps = append(deps, witLocalRefs(owner, child)...)
	}
	return deps
}

func witLocalRefs(
	owner *WitInterface,
	t *WitType,
) (refs []*WitType) {
	if t == nil {
		return nil
	}
	if t.Interface == owner {
		return []*WitType{t}
	}
	if t.Interface != nil {
		return nil
	}
	for _, child := range witChildren(t) {
		refs = append(refs, witLocalRefs(owner, child)...)
	}
	return refs
}

func witChildren(t *WitType) (children []*WitType) {
	switch t.Kind {
	case WitKindAlias, WitKindList, WitKindOption, WitKindOwn, WitKindBorrow:
		return []*WitType{t.Elem}
	case WitKindResult:
		return []*WitType{t.Ok, t.Err}
	case WitKindTuple:
		return t.Elems
	case WitKindRecord:
		for _, field := range t.Fields {
			children = append(children, field.Type)
		}
	case WitKindVariant:
		for _, current := range t.Cases {
			children = append(children, current.Payload)
		}
	case WitKindPrimitive, WitKindNamed, WitKindEnum, WitKindFlags, WitKindResource:
		return nil
	}
	return children
}
