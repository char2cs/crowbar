package gen

import (
	"github.com/char2cs/crowbar/api/tools/witbind/internal/gen/collect"
	"github.com/char2cs/crowbar/api/tools/witbind/internal/gen/typing"
	"github.com/char2cs/crowbar/api/tools/witbind/internal/wit/model"
)

const (
	genLiftPackage  = "lift"
	genLowerPackage = "lower"
)

func genSidePackage(dir collect.Direction) string {
	if dir == collect.Lift {
		return genLiftPackage
	}
	return genLowerPackage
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
