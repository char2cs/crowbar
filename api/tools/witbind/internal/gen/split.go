package gen

import (
	"fmt"
	"slices"

	"github.com/char2cs/crowbar/api/tools/witbind/internal/gen/assemble"
	codecpkg "github.com/char2cs/crowbar/api/tools/witbind/internal/gen/codec"
	"github.com/char2cs/crowbar/api/tools/witbind/internal/gen/collect"
	"github.com/char2cs/crowbar/api/tools/witbind/internal/gen/function"
	layoutpkg "github.com/char2cs/crowbar/api/tools/witbind/internal/gen/layout"
	"github.com/char2cs/crowbar/api/tools/witbind/internal/gen/spec"
	"github.com/char2cs/crowbar/api/tools/witbind/internal/gen/typing"
	"github.com/char2cs/crowbar/api/tools/witbind/internal/wit/model"
)

const (
	genMaxFiles      = 6
	genUnitLines     = 450
	genAliasName     = "alias"
	genSplitFunction = "interface %s is too large for one package and declares functions"
	genSplitTwice    = "interfaces %s and %s are both too large for one package"
)

func genPlans(
	scope *collect.Scope,
	layout *layoutpkg.Layout,
	collectors map[*model.Interface]*collect.Plan,
) (
	plans []*interfacePlan,
	err error,
) {
	var splitName string
	for _, iface := range scope.All() {
		plan := genNewPlan(scope, layout, collectors[iface])
		if err = genAdmit(plan, plans, splitName); err != nil {
			return nil, err
		}
		if plan.split {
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
		return &spec.Error{Subject: plan.iface.ID, Reason: fmt.Sprintf(genSplitFunction, plan.iface.ID)}
	}
	if previous != "" {
		return &spec.Error{Subject: plan.iface.ID, Reason: fmt.Sprintf(genSplitTwice, previous, plan.iface.ID)}
	}
	return nil
}

func genNewPlan(
	scope *collect.Scope,
	layout *layoutpkg.Layout,
	collector *collect.Plan,
) *interfacePlan {
	source := genInterfaceSource(scope, collector.Qual, layout, collector.Owner)
	units := assemble.Chunks(source, genUnitLines)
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

func genAdmit(
	plan *interfacePlan,
	admitted []*interfacePlan,
	previousSplit string,
) error {
	duplicate := slices.ContainsFunc(admitted, func(other *interfacePlan) bool {
		return other.dir == plan.dir
	})
	if duplicate {
		return &spec.Error{Subject: plan.iface.ID, Reason: fmt.Sprintf(genDuplicateFile, plan.dir)}
	}
	if !plan.split {
		return nil
	}
	return genCheckSplit(plan, previousSplit)
}
