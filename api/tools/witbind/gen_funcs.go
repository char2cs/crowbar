package witbind

import "fmt"

const genConstructorPrefix = "New"

func genResourcesOf(iface *WitInterface) (resources []*WitType) {
	for _, definition := range iface.Types {
		if definition.Kind == WitKindResource {
			resources = append(resources, definition)
		}
	}
	return resources
}

func genFuncsOf(iface *WitInterface) (funcs []genFunc) {
	for _, function := range iface.Funcs {
		funcs = append(funcs, genFunc{Func: function, Wire: function.Name, Go: genExported(function.Name)})
	}
	for _, resource := range genResourcesOf(iface) {
		for _, method := range resource.Methods {
			funcs = append(funcs, genMethodOf(resource, method))
		}
	}
	return funcs
}

func genMethodOf(
	resource *WitType,
	method *WitFunc,
) (member genFunc) {
	owner := genTypeName(resource)
	member = genFunc{Func: method, Resource: resource}
	switch method.Kind {
	case WitFuncStatic:
		member.Wire = fmt.Sprintf(genStaticWire, resource.Name, method.Name)
		member.Go = owner + genExported(method.Name)
	case WitFuncConstructor:
		member.Wire = fmt.Sprintf(genConstructorWire, resource.Name)
		member.Go = genConstructorPrefix + owner
	case WitFuncFree, WitFuncMethod:
		member.Wire = fmt.Sprintf(genMethodWire, resource.Name, method.Name)
		member.Go = genExported(method.Name)
	}
	return member
}

func (f genFunc) hasSelf() bool {
	return f.Func.Kind == WitFuncMethod
}
