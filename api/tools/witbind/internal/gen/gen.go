package gen

import (
	"cmp"
	"fmt"
	"slices"

	"github.com/char2cs/crowbar/api/tools/witbind/internal/gen/callable"
	"github.com/char2cs/crowbar/api/tools/witbind/internal/gen/collect"
	"github.com/char2cs/crowbar/api/tools/witbind/internal/gen/entry"
	"github.com/char2cs/crowbar/api/tools/witbind/internal/gen/layout"
	"github.com/char2cs/crowbar/api/tools/witbind/internal/gen/spec"
	"github.com/char2cs/crowbar/api/tools/witbind/internal/wit/contract"
)

const (
	genMissingPackage  = "package name is required"
	genExportResources = "exported interface %s declares resources"
	genDuplicateFile   = "file %s is produced by two interfaces"
)

func Build(
	loaded *contract.Contract,
	options spec.Options,
) (
	files []spec.File,
	err error,
) {
	if options.Package == "" {
		return nil, &spec.Error{Subject: options.World, Reason: genMissingPackage}
	}
	scope, err := collect.NewScope(loaded, options.World)
	if err != nil {
		return nil, err
	}
	geometry := layout.New()
	entries, err := genCollect(scope)
	if err != nil {
		return nil, err
	}
	support, err := genSupportFiles(options.Package, entries)
	if err != nil {
		return nil, err
	}
	generated, err := genGeneratedFiles(options.Package, scope, geometry, entries)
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
	entries []*entry.Entry,
	err error,
) {
	collector := collect.New()
	for _, iface := range scope.Imports {
		if err = collector.CollectInterface(iface, entry.Lift, entry.Lower); err != nil {
			return nil, err
		}
	}
	for _, iface := range scope.Exports {
		if len(callable.ResourcesOf(iface)) > 0 {
			return nil, &spec.Error{Subject: iface.ID, Reason: fmt.Sprintf(genExportResources, iface.ID)}
		}
		if err = collector.CollectInterface(iface, entry.Lower, entry.Lift); err != nil {
			return nil, err
		}
	}
	return collector.Sorted(), nil
}
