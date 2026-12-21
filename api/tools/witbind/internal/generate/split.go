package generate

import (
	"fmt"
	"path"

	"github.com/char2cs/crowbar/api/tools/witbind/internal/assemble"
	"github.com/char2cs/crowbar/api/tools/witbind/internal/chunk"
	codecpkg "github.com/char2cs/crowbar/api/tools/witbind/internal/codec"
	"github.com/char2cs/crowbar/api/tools/witbind/internal/collect"
	"github.com/char2cs/crowbar/api/tools/witbind/internal/failure"
	"github.com/char2cs/crowbar/api/tools/witbind/internal/function"
	layoutpkg "github.com/char2cs/crowbar/api/tools/witbind/internal/layout"
	"github.com/char2cs/crowbar/api/tools/witbind/internal/model"
	"github.com/char2cs/crowbar/api/tools/witbind/internal/typing"
)

const (
	genMaxFiles      = 6
	genUnitLines     = 450
	genLiftPackage   = "lift"
	genLowerPackage  = "lower"
	genAliasName     = "alias"
	genSplitFunction = "interface %s is too large for one package and declares functions"
	genSplitTwice    = "interfaces %s and %s are both too large for one package"
)

type interfacePlan struct {
	iface *model.Interface
	dir   string
	units []string
	split bool
}

type side struct {
	pkg string
	dir collect.Direction
}

func genSides() []side {
	return []side{{pkg: genLiftPackage, dir: collect.Lift}, {pkg: genLowerPackage, dir: collect.Lower}}
}

type routes struct {
	split map[*model.Interface]bool
}

func (r routes) Lift(owner *model.Interface) string {
	return r.name(owner, genLiftPackage)
}

func (r routes) Lower(owner *model.Interface) string {
	return r.name(owner, genLowerPackage)
}

func (r routes) name(
	owner *model.Interface,
	splitName string,
) string {
	if r.split[owner] {
		return splitName
	}
	return typing.GoPackage(owner.Name)
}

func genRoutes(plans []*interfacePlan) routes {
	split := make(map[*model.Interface]bool)
	for _, plan := range plans {
		split[plan.iface] = plan.split
	}
	return routes{split: split}
}

func genPlans(
	scope *collect.Scope,
	layout *layoutpkg.Layout,
	collectors map[*model.Interface]*collect.Plan,
) (
	plans []*interfacePlan,
	err error,
) {
	seen := make(map[string]bool)
	var splitName string
	for _, iface := range scope.All() {
		plan := genNewPlan(scope, layout, collectors[iface])
		if seen[plan.dir] {
			return nil, &failure.Error{Subject: iface.ID, Reason: fmt.Sprintf(genDuplicateFile, plan.dir)}
		}
		seen[plan.dir] = true
		if plan.split {
			if err = genCheckSplit(plan, splitName); err != nil {
				return nil, err
			}
			splitName = plan.iface.ID
		}
		plans = append(plans, plan)
	}
	return plans, nil
}

func genCheckSplit(
	plan *interfacePlan,
	previous string,
) error {
	if len(function.FuncsOf(plan.iface)) > 0 {
		return &failure.Error{Subject: plan.iface.ID, Reason: fmt.Sprintf(genSplitFunction, plan.iface.ID)}
	}
	if previous != "" {
		return &failure.Error{Subject: plan.iface.ID, Reason: fmt.Sprintf(genSplitTwice, previous, plan.iface.ID)}
	}
	return nil
}

func genNewPlan(
	scope *collect.Scope,
	layout *layoutpkg.Layout,
	collector *collect.Plan,
) *interfacePlan {
	source := genInterfaceSource(scope, collector.Qual, layout, collector.Owner)
	units := chunk.Split(source, genUnitLines)
	if len(units) == 0 {
		units = []string{source}
	}
	parts := codecpkg.Emit(collector.Qual, layout, collector.Sorted(), routes{})
	return &interfacePlan{
		iface: collector.Owner,
		dir:   typing.GoPackage(collector.Owner.Name),
		units: units,
		split: len(units)+len(parts) > genMaxFiles,
	}
}

func (p *interfacePlan) files(
	layout *layoutpkg.Layout,
	collector *collect.Plan,
	router routes,
	imports assemble.Imports,
) (
	files []assemble.File,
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

func (p *interfacePlan) splitFiles(
	files []assemble.File,
	layout *layoutpkg.Layout,
	collector *collect.Plan,
	router routes,
	imports assemble.Imports,
) (
	result []assemble.File,
	err error,
) {
	for _, side := range genSides() {
		var entries []*collect.Entry
		for _, entry := range collector.Sorted() {
			if restricted, kept := entry.Only(side.dir); kept {
				entries = append(entries, restricted)
			}
		}
		parts := codecpkg.Emit(collector.Qual, layout, entries, router)
		codec, codecErr := genCodecFiles(path.Join(p.dir, side.pkg), side.pkg, parts, imports)
		if codecErr != nil {
			return nil, codecErr
		}
		aliases, aliasErr := genAliasFile(p, side.pkg, imports)
		if aliasErr != nil {
			return nil, aliasErr
		}
		files = append(append(files, codec...), aliases)
	}
	return files, nil
}
