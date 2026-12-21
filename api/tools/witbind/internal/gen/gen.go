package gen

import (
	"cmp"
	"fmt"
	"path"
	"slices"
	"strings"

	"github.com/char2cs/crowbar/api/tools/witbind/internal/gen/abi"
	"github.com/char2cs/crowbar/api/tools/witbind/internal/gen/assemble"
	codecpkg "github.com/char2cs/crowbar/api/tools/witbind/internal/gen/codec"
	"github.com/char2cs/crowbar/api/tools/witbind/internal/gen/collect"
	"github.com/char2cs/crowbar/api/tools/witbind/internal/gen/function"
	"github.com/char2cs/crowbar/api/tools/witbind/internal/gen/host"
	layoutpkg "github.com/char2cs/crowbar/api/tools/witbind/internal/gen/layout"
	"github.com/char2cs/crowbar/api/tools/witbind/internal/gen/spec"
	"github.com/char2cs/crowbar/api/tools/witbind/internal/gen/typing"
	worldpkg "github.com/char2cs/crowbar/api/tools/witbind/internal/gen/world"
	"github.com/char2cs/crowbar/api/tools/witbind/internal/gen/writer"
	contractpkg "github.com/char2cs/crowbar/api/tools/witbind/internal/wit/contract"
	"github.com/char2cs/crowbar/api/tools/witbind/internal/wit/model"
)

const (
	genWorldFile       = "world_witbind.go"
	genGoSuffix        = "_witbind.go"
	genUnitName        = "iface"
	genMissingPackage  = "package name is required"
	genMissingImport   = "import path is required"
	genExportResources = "exported interface %s declares resources"
	genDuplicateFile   = "package %s is produced by two interfaces"
)

func Generate(
	contract *contractpkg.Contract,
	options spec.Options,
) (
	files []spec.File,
	err error,
) {
	if options.Package == "" {
		return nil, &spec.Error{Subject: options.World, Reason: genMissingPackage}
	}
	if options.Import == "" {
		return nil, &spec.Error{Subject: options.World, Reason: genMissingImport}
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
	left spec.File,
	right spec.File,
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
			return nil, &spec.Error{Subject: iface.ID, Reason: fmt.Sprintf(genExportResources, iface.ID)}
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
	options spec.Options,
	scope *collect.Scope,
	collectors map[*model.Interface]*collect.Plan,
) (
	files []spec.File,
	err error,
) {
	layout := layoutpkg.New()
	plans, err := genPlans(scope, layout, collectors)
	if err != nil {
		return nil, err
	}
	imports := assemble.Imports{Base: options.Import, Siblings: genSiblingNames(plans)}
	world, err := assemble.Assemble(genWorldFile, options.Package, worldpkg.Emit(scope, genImpls(scope)), imports)
	if err != nil {
		return nil, err
	}
	files = append(files, world)
	routes := genRoutes(plans)
	for _, plan := range plans {
		planFiles, planErr := plan.files(layout, collectors[plan.iface], routes, imports)
		if planErr != nil {
			return nil, planErr
		}
		files = append(files, planFiles...)
	}
	return files, nil
}

func genImpls(scope *collect.Scope) (impls []*model.Interface) {
	for _, iface := range scope.Imports {
		if host.HasImpl(iface) {
			impls = append(impls, iface)
		}
	}
	return impls
}

func genSiblingNames(plans []*interfacePlan) (names []string) {
	names = append(names, typing.AbiPackage)
	for _, plan := range plans {
		names = append(names, plan.dir)
		if plan.split {
			names = append(names, path.Join(plan.dir, genLiftPackage), path.Join(plan.dir, genLowerPackage))
		}
	}
	return names
}

func genInterfaceSource(
	scope *collect.Scope,
	q typing.Qual,
	layout *layoutpkg.Layout,
	iface *model.Interface,
) string {
	var w writer.Writer
	if slices.Contains(scope.Exports, iface) {
		host.EmitExported(&w, q, layout, iface)
		return w.String()
	}
	host.EmitImported(&w, q, layout, iface)
	return w.String()
}

func genUnitFileName(
	dir string,
	index int,
) string {
	name := genUnitName
	if index > 0 {
		name = fmt.Sprintf("%s%d", genUnitName, index+1)
	}
	return path.Join(dir, name+genGoSuffix)
}

func genCodecFiles(
	dir string,
	pkg string,
	parts []codecpkg.Part,
	imports assemble.Imports,
) (
	files []spec.File,
	err error,
) {
	for _, part := range parts {
		file, assembleErr := assemble.Assemble(path.Join(dir, part.Name+genGoSuffix), pkg, part.Source, imports)
		if assembleErr != nil {
			return nil, assembleErr
		}
		files = append(files, file)
	}
	return files, nil
}

func genAliasFile(
	plan *interfacePlan,
	pkg string,
	imports assemble.Imports,
) (
	file spec.File,
	err error,
) {
	source, err := assemble.Alias(plan.dir, strings.Join(plan.units, "\n"))
	if err != nil {
		return file, err
	}
	return assemble.Assemble(path.Join(plan.dir, pkg, genAliasName+genGoSuffix), pkg, source, imports)
}
