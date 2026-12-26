package gen

import (
	"path"

	"github.com/char2cs/crowbar/api/tools/witbind/internal/gen/assemble"
	codecpkg "github.com/char2cs/crowbar/api/tools/witbind/internal/gen/codec"
	"github.com/char2cs/crowbar/api/tools/witbind/internal/gen/collect"
	layoutpkg "github.com/char2cs/crowbar/api/tools/witbind/internal/gen/layout"
	"github.com/char2cs/crowbar/api/tools/witbind/internal/gen/spec"
	"github.com/char2cs/crowbar/api/tools/witbind/internal/wit/model"
)

type interfacePlan struct {
	iface *model.Interface
	dir   string
	units []string
	split bool
}

func (p *interfacePlan) files(
	layout *layoutpkg.Layout,
	collector *collect.Plan,
	router routes,
	imports assemble.Imports,
) (
	files []spec.File,
	err error,
) {
	for index, unit := range p.units {
		file, assembleErr := assemble.Assemble(genUnitFileName(p.dir, index), p.dir, unit, imports)
		if assembleErr != nil {
			return nil, assembleErr
		}
		files = append(files, file)
	}
	if p.split {
		return p.splitFiles(files, layout, collector, router, imports)
	}
	parts := codecpkg.Emit(collector.Qual, layout, collector.Sorted(), router)
	codec, err := genCodecFiles(p.dir, p.dir, parts, imports)
	return append(files, codec...), err
}

func genSideEntries(
	collector *collect.Plan,
	dir collect.Direction,
) (entries []*collect.Entry) {
	for _, entry := range collector.Sorted() {
		if restricted, kept := entry.Only(dir); kept {
			entries = append(entries, restricted)
		}
	}
	return entries
}

func (p *interfacePlan) splitFiles(
	files []spec.File,
	layout *layoutpkg.Layout,
	collector *collect.Plan,
	router routes,
	imports assemble.Imports,
) (
	result []spec.File,
	err error,
) {
	for _, dir := range []collect.Direction{collect.Lift, collect.Lower} {
		pkg := genSidePackage(dir)
		parts := codecpkg.Emit(collector.Qual, layout, genSideEntries(collector, dir), router)
		codec, codecErr := genCodecFiles(path.Join(p.dir, pkg), pkg, parts, imports)
		if codecErr != nil {
			return nil, codecErr
		}
		aliases, aliasErr := genAliasFile(p, pkg, imports)
		if aliasErr != nil {
			return nil, aliasErr
		}
		files = append(append(files, codec...), aliases)
	}
	return files, nil
}
