package witbind

import (
	"fmt"
	"slices"
	"strings"
)

func genImplFuncs(iface *WitInterface) (funcs []genFunc) {
	for _, member := range genFuncsOf(iface) {
		if !member.hasSelf() {
			funcs = append(funcs, member)
		}
	}
	return funcs
}

func genHasImpl(iface *WitInterface) bool {
	return len(genImplFuncs(iface)) > 0
}

func genEmitImported(
	w *genWriter,
	layout *genLayout,
	iface *WitInterface,
) {
	name := genExported(iface.Name)
	w.emitf(genIDConst, name, iface.ID)
	genEmitTypes(w, iface)
	genEmitImplDecl(w, iface)
	w.emitf(genStateDecl, genStateType(iface), genStateFields(iface))
	w.emitf(genBindingNew, name, genBuilderBody(iface))
	w.emitf(genInstantiate, name, genImplParamOf(iface), genImplCheckOf(iface), genStateType(iface), genImplInitOf(iface), genResourceAssigns(iface))
	for _, member := range genFuncsOf(iface) {
		genEmitWrapper(w, layout, iface, member)
	}
}

func genEmitImplDecl(
	w *genWriter,
	iface *WitInterface,
) {
	if !genHasImpl(iface) {
		return
	}
	var methods strings.Builder
	for _, member := range genImplFuncs(iface) {
		fmt.Fprintf(&methods, genDeclMethod, genSignatureOf(member))
	}
	w.emitf(genImplDecl, genExported(iface.Name), methods.String())
}

func genStateFields(iface *WitInterface) string {
	var fields strings.Builder
	if genHasImpl(iface) {
		fmt.Fprintf(&fields, genStateImpl, genExported(iface.Name))
	}
	for _, resource := range genResourcesOf(iface) {
		fmt.Fprintf(&fields, genStateRes, genResourceField(resource))
	}
	return fields.String()
}

func genImplParamOf(iface *WitInterface) string {
	if !genHasImpl(iface) {
		return ""
	}
	return fmt.Sprintf(genImplParam, genExported(iface.Name))
}

func genImplCheckOf(iface *WitInterface) string {
	if !genHasImpl(iface) {
		return ""
	}
	return fmt.Sprintf(genImplCheck, genExported(iface.Name))
}

func genImplInitOf(iface *WitInterface) string {
	if !genHasImpl(iface) {
		return ""
	}
	return genImplInit
}

func genResourceAssigns(iface *WitInterface) string {
	var assigns strings.Builder
	for _, resource := range genResourcesOf(iface) {
		field := genResourceField(resource)
		fmt.Fprintf(&assigns, genResourceTR, field, resource.Name, genExported(iface.Name), field)
	}
	return assigns.String()
}

func genBuilderBody(iface *WitInterface) string {
	var w genWriter
	decl := newGenHostDecl(&w)
	decl.declareInterface(iface)
	for _, member := range genFuncsOf(iface) {
		w.raw(genAddFunctionLine(decl, iface, member))
	}
	return w.String()
}

func (d *genHostDecl) declareInterface(iface *WitInterface) {
	for _, use := range iface.Uses {
		index := slices.IndexFunc(use.From.Types, func(candidate *WitType) bool {
			return candidate.Name == use.Name
		})
		if index >= 0 {
			d.declare(use.From.Types[index], useName(use))
		}
	}
	for _, definition := range iface.Types {
		d.declare(definition, definition.Name)
	}
	for _, member := range genFuncsOf(iface) {
		d.declareFunc(member)
	}
}

func (d *genHostDecl) declareFunc(member genFunc) {
	for _, current := range genParamTypes(member) {
		resolved := genResolve(current)
		d.declare(resolved, resolved.Name)
	}
	if member.Func.Result != nil {
		resolved := genResolve(member.Func.Result)
		d.declare(resolved, resolved.Name)
	}
}

func genAddFunctionLine(
	d *genHostDecl,
	iface *WitInterface,
	member genFunc,
) string {
	var params []string
	if member.hasSelf() {
		params = append(params, fmt.Sprintf(genHostSelf, fmt.Sprintf(genHostBorrow, fmt.Sprintf(genHostResVar, genKey(member.Resource)))))
	}
	for _, param := range member.Func.Params {
		params = append(params, fmt.Sprintf(genHostParam, param.Name, d.expr(param.Type)))
	}
	var results []string
	if member.Func.Result != nil {
		results = append(results, fmt.Sprintf(genHostResultD, d.expr(member.Func.Result)))
	}
	return fmt.Sprintf(genAddFunction, member.Wire, strings.Join(params, genHostListJoiner), strings.Join(results, genHostListJoiner), genWrapperName(iface, member))
}
