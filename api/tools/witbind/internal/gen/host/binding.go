package host

import (
	"fmt"
	"strings"

	"github.com/char2cs/crowbar/api/tools/witbind/internal/gen/function"
	"github.com/char2cs/crowbar/api/tools/witbind/internal/gen/handle"
	layoutpkg "github.com/char2cs/crowbar/api/tools/witbind/internal/gen/layout"
	"github.com/char2cs/crowbar/api/tools/witbind/internal/gen/typing"
	"github.com/char2cs/crowbar/api/tools/witbind/internal/gen/writer"
	"github.com/char2cs/crowbar/api/tools/witbind/internal/wit/model"
)

func genImplFuncs(iface *model.Interface) (funcs []function.Func) {
	for _, member := range function.FuncsOf(iface) {
		if !member.HasSelf() {
			funcs = append(funcs, member)
		}
	}
	return funcs
}

func HasImpl(iface *model.Interface) bool {
	return len(genImplFuncs(iface)) > 0
}

func EmitImported(
	w *writer.Writer,
	q typing.Qual,
	layout *layoutpkg.Layout,
	iface *model.Interface,
) {
	w.Emitf(IDConst, iface.ID)
	EmitTypes(w, q, iface)
	genEmitImplDecl(w, q, iface)
	w.Emitf(genStateDecl, handle.StateType(iface), genStateFields(iface))
	w.Emitf(genBindingNew, genBuilderBody(iface))
	w.Emitf(genInstantiate, genImplParamOf(iface), genImplCheckOf(iface), handle.StateType(iface), genImplInitOf(iface), genResourceAssigns(iface))
	for _, member := range function.FuncsOf(iface) {
		EmitWrapper(w, layout, iface, member)
	}
}

func genEmitImplDecl(
	w *writer.Writer,
	q typing.Qual,
	iface *model.Interface,
) {
	if !HasImpl(iface) {
		return
	}
	var methods strings.Builder
	for _, member := range genImplFuncs(iface) {
		fmt.Fprintf(&methods, Method, SignatureOf(q, member))
	}
	w.Emitf(genImplDecl, methods.String())
}

func genStateFields(iface *model.Interface) string {
	var fields strings.Builder
	if HasImpl(iface) {
		fields.WriteString(genStateImpl)
	}
	for _, resource := range function.ResourcesOf(iface) {
		fmt.Fprintf(&fields, genStateRes, handle.ResourceField(resource))
	}
	return fields.String()
}

func genImplParamOf(iface *model.Interface) string {
	if !HasImpl(iface) {
		return ""
	}
	return genImplParam
}

func genImplCheckOf(iface *model.Interface) string {
	if !HasImpl(iface) {
		return ""
	}
	return genImplCheck
}

func genImplInitOf(iface *model.Interface) string {
	if !HasImpl(iface) {
		return ""
	}
	return genImplInit
}

func genResourceAssigns(iface *model.Interface) string {
	var assigns strings.Builder
	for _, resource := range function.ResourcesOf(iface) {
		field := handle.ResourceField(resource)
		fmt.Fprintf(&assigns, genResourceTR, field, resource.Name)
	}
	return assigns.String()
}

func genBuilderBody(iface *model.Interface) string {
	var w writer.Writer
	decl := NewDecl(&w)
	decl.DeclareInterface(iface)
	for _, member := range function.FuncsOf(iface) {
		w.Raw(genAddFunctionLine(decl, iface, member))
	}
	return w.String()
}

func genAddFunctionLine(
	d *Decl,
	iface *model.Interface,
	member function.Func,
) string {
	var params []string
	if member.HasSelf() {
		params = append(params, fmt.Sprintf(genHostSelf, fmt.Sprintf(Borrow, fmt.Sprintf(ResVar, typing.Key(member.Resource)))))
	}
	for _, param := range member.Func.Params {
		params = append(params, fmt.Sprintf(genHostParam, param.Name, d.Expr(param.Type)))
	}
	var results []string
	if member.Func.Result != nil {
		results = append(results, fmt.Sprintf(genHostResultD, d.Expr(member.Func.Result)))
	}
	return fmt.Sprintf(genAddFunction, member.Wire, strings.Join(params, ListJoiner), strings.Join(results, ListJoiner), WrapperName(iface, member))
}
