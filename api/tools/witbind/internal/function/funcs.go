package function

import (
	"fmt"

	"github.com/char2cs/crowbar/api/tools/witbind/internal/model"
	"github.com/char2cs/crowbar/api/tools/witbind/internal/typing"
)

const genConstructorPrefix = "New"

func ResourcesOf(iface *model.Interface) (resources []*model.Type) {
	for _, definition := range iface.Types {
		if definition.Kind == model.KindResource {
			resources = append(resources, definition)
		}
	}
	return resources
}

func FuncsOf(iface *model.Interface) (funcs []Func) {
	for _, function := range iface.Funcs {
		funcs = append(funcs, Func{Func: function, Wire: function.Name, Go: typing.Exported(function.Name)})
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
	owner := typing.KeyName(resource)
	member = Func{Func: method, Resource: resource}
	switch method.Kind {
	case model.FuncStatic:
		member.Wire = fmt.Sprintf(genStaticWire, resource.Name, method.Name)
		member.Go = owner + typing.Exported(method.Name)
	case model.FuncConstructor:
		member.Wire = fmt.Sprintf(genConstructorWire, resource.Name)
		member.Go = genConstructorPrefix + owner
	case model.FuncFree, model.FuncMethod:
		member.Wire = fmt.Sprintf(genMethodWire, resource.Name, method.Name)
		member.Go = typing.Exported(method.Name)
	}
	return member
}

func (f Func) HasSelf() bool {
	return f.Func.Kind == model.FuncMethod
}
