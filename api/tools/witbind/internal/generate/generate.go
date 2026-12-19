package generate

import (
	"cmp"
	"fmt"
	"path"
	"slices"

	"github.com/char2cs/crowbar/api/tools/witbind/internal/abi"
	"github.com/char2cs/crowbar/api/tools/witbind/internal/assemble"
	"github.com/char2cs/crowbar/api/tools/witbind/internal/binding"
	codecpkg "github.com/char2cs/crowbar/api/tools/witbind/internal/codec"
	"github.com/char2cs/crowbar/api/tools/witbind/internal/collect"
	contractpkg "github.com/char2cs/crowbar/api/tools/witbind/internal/contract"
	"github.com/char2cs/crowbar/api/tools/witbind/internal/export"
	"github.com/char2cs/crowbar/api/tools/witbind/internal/failure"
	"github.com/char2cs/crowbar/api/tools/witbind/internal/function"
	layoutpkg "github.com/char2cs/crowbar/api/tools/witbind/internal/layout"
	"github.com/char2cs/crowbar/api/tools/witbind/internal/model"
	"github.com/char2cs/crowbar/api/tools/witbind/internal/typing"
	worldpkg "github.com/char2cs/crowbar/api/tools/witbind/internal/world"
	"github.com/char2cs/crowbar/api/tools/witbind/internal/writer"
)

const (
	genWorldFile       = "world_witbind.go"
	genGoSuffix        = "_witbind.go"
	genCodecPrefix     = "codec_"
	genUnitName        = "iface" + genGoSuffix
	genMissingPackage  = "package name is required"
	genMissingImport   = "import path is required"
	genExportResources = "exported interface %s declares resources"
	genDuplicateFile   = "package %s is produced by two interfaces"
)

func Generate(
	contract *contractpkg.Contract,
	options Options,
) (
	files []assemble.File,
	err error,
) {
	if options.Package == "" {
		return nil, &failure.Error{Subject: options.World, Reason: genMissingPackage}
	}
	if options.Import == "" {
		return nil, &failure.Error{Subject: options.World, Reason: genMissingImport}
	}
	scope, err := collect.NewScope(contract, options.World)
	if err != nil {
		return nil, err
	}
	collectors, err := genCollect(scope)
	if err != nil {
		return nil, err
	}
	support, err := abi.SupportFiles(options.Import, genAllEntries(scope, collectors))
	if err != nil {
		return nil, err
	}
	generated, err := genGeneratedFiles(options, scope, collectors)
	if err != nil {
		return nil, err
	}
	files = append(support, generated...)
	slices.SortFunc(files, genCompareFiles)
	return files, nil
}

func genCompareFiles(
	left assemble.File,
	right assemble.File,
) int {
	return cmp.Compare(left.Name, right.Name)
}

func genCollect(scope *collect.Scope) (
	collectors map[*model.Interface]*collect.Plan,
	err error,
) {
	required := &collect.Requirements{}
	collectors = make(map[*model.Interface]*collect.Plan)
	for _, iface := range scope.All() {
		collectors[iface] = collect.NewPlan(iface, required)
	}
	for _, iface := range scope.Imports {
		if err = collectors[iface].CollectInterface(iface, collect.Lift, collect.Lower); err != nil {
			return nil, err
		}
	}
	for _, iface := range scope.Exports {
		if len(function.ResourcesOf(iface)) > 0 {
			return nil, &failure.Error{Subject: iface.ID, Reason: fmt.Sprintf(genExportResources, iface.ID)}
		}
		if err = collectors[iface].CollectInterface(iface, collect.Lower, collect.Lift); err != nil {
			return nil, err
		}
	}
	return collectors, genDrain(collectors, required)
}

func genDrain(
	collectors map[*model.Interface]*collect.Plan,
	required *collect.Requirements,
) error {
	for {
		requirement, found := required.Next()
		if !found {
			return nil
		}
		owner := collectors[requirement.Type.Interface]
		if err := owner.Add(requirement.Type, requirement.Dir); err != nil {
			return err
		}
	}
}

func genAllEntries(
	scope *collect.Scope,
	collectors map[*model.Interface]*collect.Plan,
) (entries []*collect.Entry) {
	for _, iface := range scope.All() {
		entries = append(entries, collectors[iface].Sorted()...)
	}
	return entries
}

func genGeneratedFiles(
	options Options,
	scope *collect.Scope,
	collectors map[*model.Interface]*collect.Plan,
) (
	files []assemble.File,
	err error,
) {
	imports := assemble.Imports{Base: options.Import, Siblings: genSiblingNames(scope)}
	var impls []*model.Interface
	for _, iface := range scope.Imports {
		if binding.HasImpl(iface) {
			impls = append(impls, iface)
		}
	}
	world, err := assemble.Assemble(genWorldFile, options.Package, worldpkg.Emit(scope, impls), imports)
	if err != nil {
		return nil, err
	}
	files = append(files, world)
	layout := layoutpkg.New()
	seen := make(map[string]bool)
	for _, iface := range scope.All() {
		dir := typing.GoPackage(iface.Name)
		if seen[dir] {
			return nil, &failure.Error{Subject: iface.ID, Reason: fmt.Sprintf(genDuplicateFile, dir)}
		}
		seen[dir] = true
		pair, assembleErr := genInterfaceFiles(dir, scope, layout, collectors[iface], imports)
		if assembleErr != nil {
			return nil, assembleErr
		}
		files = append(files, pair...)
	}
	return files, nil
}

func genSiblingNames(scope *collect.Scope) (names []string) {
	names = append(names, abi.Package)
	for _, iface := range scope.All() {
		names = append(names, typing.GoPackage(iface.Name))
	}
	return names
}

func genInterfaceFiles(
	dir string,
	scope *collect.Scope,
	layout *layoutpkg.Layout,
	collector *collect.Plan,
	imports assemble.Imports,
) (
	files []assemble.File,
	err error,
) {
	iface := collector.Owner
	unit, err := assemble.Assemble(path.Join(dir, genUnitName), dir, genInterfaceSource(scope, collector.Qual, layout, iface), imports)
	if err != nil {
		return nil, err
	}
	files = append(files, unit)
	for _, part := range codecpkg.Emit(collector.Qual, layout, collector.Sorted()) {
		name := path.Join(dir, genCodecPrefix+part.Group+genGoSuffix)
		codec, assembleErr := assemble.Assemble(name, dir, part.Source, imports)
		if assembleErr != nil {
			return nil, assembleErr
		}
		files = append(files, codec)
	}
	return files, nil
}

func genInterfaceSource(
	scope *collect.Scope,
	q typing.Qual,
	layout *layoutpkg.Layout,
	iface *model.Interface,
) string {
	var w writer.Writer
	if slices.Contains(scope.Exports, iface) {
		export.EmitExported(&w, q, layout, iface)
		return w.String()
	}
	binding.EmitImported(&w, q, layout, iface)
	return w.String()
}
