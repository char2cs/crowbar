package callable

import (
	"fmt"

	"github.com/char2cs/crowbar/api/tools/witbind/internal/gen/gotype"
	"github.com/char2cs/crowbar/api/tools/witbind/internal/wit/kind"
	"github.com/char2cs/crowbar/api/tools/witbind/internal/wit/model"
)

const genConstructorPrefix = "New"

func ResourcesOf(iface *model.Interface) (resources []*model.Type) {
	for _, definition := range iface.Types {
		if definition.Kind == kind.Resource {
			resources = append(resources, definition)
		}
	}
	return resources
}

func FuncsOf(iface *model.Interface) (funcs []Func) {
	for _, function := range iface.Funcs {
		funcs = append(funcs, Func{Func: function, Wire: function.Name, Go: gotype.Exported(function.Name)})
	}
	for _, resource := range ResourcesOf(iface) {
		for _, method := range resource.Methods {
			funcs = append(funcs, MethodOf(resource, method))
		}
	}
	return funcs
}

func MethodOf(
	resource *model.Type,
	method *model.Func,
) (member Func) {
	owner := gotype.TypeName(resource)
	member = Func{Func: method, Resource: resource}
	switch method.Kind {
	case kind.Static:
		member.Wire = fmt.Sprintf(genStaticWire, resource.Name, method.Name)
		member.Go = owner + gotype.Exported(method.Name)
	case kind.Constructor:
		member.Wire = fmt.Sprintf(genConstructorWire, resource.Name)
		member.Go = genConstructorPrefix + owner
	case kind.Free, kind.Method:
		member.Wire = fmt.Sprintf(genMethodWire, resource.Name, method.Name)
		member.Go = gotype.Exported(method.Name)
	}
	return member
}

func (f Func) HasSelf() bool {
	return f.Func.Kind == kind.Method
}
