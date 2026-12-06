package witbind

import (
	"cmp"
	"fmt"
	"slices"
)

const (
	genMissingPackage  = "package name is required"
	genExportResources = "exported interface %s declares resources"
	genDuplicateFile   = "file %s is produced by two interfaces"
)

func Generate(
	contract *WitContract,
	options GenOptions,
) (
	files []GenFile,
	err error,
) {
	if options.Package == "" {
		return nil, &GenError{Subject: options.World, Reason: genMissingPackage}
	}
	scope, err := newGenScope(contract, options.World)
	if err != nil {
		return nil, err
	}
	layout := newGenLayout()
	entries, err := genCollect(scope)
	if err != nil {
		return nil, err
	}
	support, err := genSupportFiles(options.Package, entries)
	if err != nil {
		return nil, err
	}
	generated, err := genGeneratedFiles(options.Package, scope, layout, entries)
	if err != nil {
		return nil, err
	}
	files = append(support, generated...)
	slices.SortFunc(files, genCompareFiles)
	return files, nil
}

func genCompareFiles(
	left GenFile,
	right GenFile,
) int {
	return cmp.Compare(left.Name, right.Name)
}

func genCollect(scope *genScope) (
	entries []*genEntry,
	err error,
) {
	collector := newGenCollector()
	for _, iface := range scope.Imports {
		if err = collector.collectInterface(iface, genLift, genLower); err != nil {
			return nil, err
		}
	}
	for _, iface := range scope.Exports {
		if len(genResourcesOf(iface)) > 0 {
			return nil, &GenError{Subject: iface.ID, Reason: fmt.Sprintf(genExportResources, iface.ID)}
		}
		if err = collector.collectInterface(iface, genLower, genLift); err != nil {
			return nil, err
		}
	}
	return collector.sorted(), nil
}

func genGeneratedFiles(
	pkg string,
	scope *genScope,
	layout *genLayout,
	entries []*genEntry,
) (
	files []GenFile,
	err error,
) {
	codec, err := genAssemble(genCodecFile, pkg, genEmitCodecs(layout, entries))
	if err != nil {
		return nil, err
	}
	var impls []*WitInterface
	for _, iface := range scope.Imports {
		if genHasImpl(iface) {
			impls = append(impls, iface)
		}
	}
	world, err := genAssemble(genWorldFile, pkg, genEmitWorld(scope, impls))
	if err != nil {
		return nil, err
	}
	files = append(files, codec, world)
	interfaces, err := genInterfaceFiles(pkg, scope, layout)
	if err != nil {
		return nil, err
	}
	return append(files, interfaces...), nil
}

func genInterfaceFiles(
	pkg string,
	scope *genScope,
	layout *genLayout,
) (
	files []GenFile,
	err error,
) {
	seen := make(map[string]bool)
	for _, iface := range scope.all() {
		name := genSnake(iface.Name) + genGoSuffix
		if seen[name] {
			return nil, &GenError{Subject: iface.ID, Reason: fmt.Sprintf(genDuplicateFile, name)}
		}
		seen[name] = true
		file, assembleErr := genAssemble(name, pkg, genInterfaceSource(scope, layout, iface))
		if assembleErr != nil {
			return nil, assembleErr
		}
		files = append(files, file)
	}
	return files, nil
}

func genInterfaceSource(
	scope *genScope,
	layout *genLayout,
	iface *WitInterface,
) string {
	var w genWriter
	if slices.Contains(scope.Exports, iface) {
		genEmitExported(&w, layout, iface)
		return w.String()
	}
	genEmitImported(&w, layout, iface)
	return w.String()
}
