package binding

import (
	"fmt"
	"strings"

	declpkg "github.com/char2cs/crowbar/api/tools/witbind/internal/decl"
	"github.com/char2cs/crowbar/api/tools/witbind/internal/function"
	"github.com/char2cs/crowbar/api/tools/witbind/internal/handle"
	"github.com/char2cs/crowbar/api/tools/witbind/internal/host"
	layoutpkg "github.com/char2cs/crowbar/api/tools/witbind/internal/layout"
	"github.com/char2cs/crowbar/api/tools/witbind/internal/model"
	"github.com/char2cs/crowbar/api/tools/witbind/internal/typing"
	"github.com/char2cs/crowbar/api/tools/witbind/internal/wrapper"
	"github.com/char2cs/crowbar/api/tools/witbind/internal/writer"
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
	declpkg.EmitTypes(w, q, iface)
	genEmitImplDecl(w, q, iface)
	w.Emitf(genStateDecl, handle.StateType(iface), genStateFields(iface))
	w.Emitf(genBindingNew, genBuilderBody(iface))
	w.Emitf(genInstantiate, genImplParamOf(iface), genImplCheckOf(iface), handle.StateType(iface), genImplInitOf(iface), genResourceAssigns(iface))
	for _, member := range function.FuncsOf(iface) {
		wrapper.Emit(w, layout, iface, member)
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
		fmt.Fprintf(&methods, declpkg.Method, declpkg.SignatureOf(q, member))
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
	decl := host.NewDecl(&w)
	decl.DeclareInterface(iface)
	for _, member := range function.FuncsOf(iface) {
		w.Raw(genAddFunctionLine(decl, iface, member))
	}
	return w.String()
}

func genAddFunctionLine(
	d *host.Decl,
	iface *model.Interface,
	member function.Func,
) string {
	var params []string
	if member.HasSelf() {
		params = append(params, fmt.Sprintf(genHostSelf, fmt.Sprintf(host.Borrow, fmt.Sprintf(host.ResVar, typing.Key(member.Resource)))))
	}
	for _, param := range member.Func.Params {
		params = append(params, fmt.Sprintf(genHostParam, param.Name, d.Expr(param.Type)))
	}
	var results []string
	if member.Func.Result != nil {
		results = append(results, fmt.Sprintf(genHostResultD, d.Expr(member.Func.Result)))
	}
	return fmt.Sprintf(genAddFunction, member.Wire, strings.Join(params, host.ListJoiner), strings.Join(results, host.ListJoiner), wrapper.Name(iface, member))
}
