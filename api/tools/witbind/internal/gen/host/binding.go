package host

import (
	"fmt"
	"strings"

	"github.com/char2cs/crowbar/api/tools/witbind/internal/gen/callable"
	"github.com/char2cs/crowbar/api/tools/witbind/internal/gen/codec"
	"github.com/char2cs/crowbar/api/tools/witbind/internal/gen/declare"
	"github.com/char2cs/crowbar/api/tools/witbind/internal/gen/gotype"
	"github.com/char2cs/crowbar/api/tools/witbind/internal/gen/layout"
	"github.com/char2cs/crowbar/api/tools/witbind/internal/gen/text"
	"github.com/char2cs/crowbar/api/tools/witbind/internal/gen/write"
	"github.com/char2cs/crowbar/api/tools/witbind/internal/wit/model"
)

func genImplFuncs(iface *model.Interface) (funcs []callable.Func) {
	for _, member := range callable.FuncsOf(iface) {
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
	w *write.Emitter,
	geometry *layout.Layout,
	iface *model.Interface,
) {
	name := gotype.Exported(iface.Name)
	w.Emitf(text.IDConst, name, iface.ID)
	declare.EmitTypes(w, iface)
	genEmitImplDecl(w, iface)
	w.Emitf(text.StateDecl, codec.StateType(iface), genStateFields(iface))
	w.Emitf(text.BindingNew, name, genBuilderBody(iface))
	w.Emitf(text.Instantiate, name, genImplParamOf(iface), genImplCheckOf(iface), codec.StateType(iface), genImplInitOf(iface), genResourceAssigns(iface))
	for _, member := range callable.FuncsOf(iface) {
		genEmitWrapper(w, geometry, iface, member)
	}
}

func genEmitImplDecl(
	w *write.Emitter,
	iface *model.Interface,
) {
	if !HasImpl(iface) {
		return
	}
	var methods strings.Builder
	for _, member := range genImplFuncs(iface) {
		fmt.Fprintf(&methods, declare.DeclMethod, declare.SignatureOf(member))
	}
	w.Emitf(text.ImplDecl, gotype.Exported(iface.Name), methods.String())
}

func genStateFields(iface *model.Interface) string {
	var fields strings.Builder
	if HasImpl(iface) {
		fmt.Fprintf(&fields, text.StateImpl, gotype.Exported(iface.Name))
	}
	for _, resource := range callable.ResourcesOf(iface) {
		fmt.Fprintf(&fields, text.StateRes, codec.ResourceField(resource))
	}
	return fields.String()
}

func genImplParamOf(iface *model.Interface) string {
	if !HasImpl(iface) {
		return ""
	}
	return fmt.Sprintf(text.ImplParam, gotype.Exported(iface.Name))
}

func genImplCheckOf(iface *model.Interface) string {
	if !HasImpl(iface) {
		return ""
	}
	return fmt.Sprintf(text.ImplCheck, gotype.Exported(iface.Name))
}

func genImplInitOf(iface *model.Interface) string {
	if !HasImpl(iface) {
		return ""
	}
	return text.ImplInit
}

func genResourceAssigns(iface *model.Interface) string {
	var assigns strings.Builder
	for _, resource := range callable.ResourcesOf(iface) {
		field := codec.ResourceField(resource)
		fmt.Fprintf(&assigns, text.ResourceTR, field, resource.Name, gotype.Exported(iface.Name), field)
	}
	return assigns.String()
}

func genBuilderBody(iface *model.Interface) string {
	var w write.Emitter
	decl := declare.NewHostDecl(&w)
	decl.DeclareInterface(iface)
	for _, member := range callable.FuncsOf(iface) {
		w.Raw(genAddFunctionLine(decl, iface, member))
	}
	return w.String()
}

func genAddFunctionLine(
	d *declare.HostDecl,
	iface *model.Interface,
	member callable.Func,
) string {
	var params []string
	if member.HasSelf() {
		params = append(params, fmt.Sprintf(text.HostSelf, fmt.Sprintf(declare.HostBorrow, fmt.Sprintf(declare.HostResVar, gotype.Key(member.Resource)))))
	}
	for _, param := range member.Func.Params {
		params = append(params, fmt.Sprintf(text.HostParam, param.Name, d.Expr(param.Type)))
	}
	var results []string
	if member.Func.Result != nil {
		results = append(results, fmt.Sprintf(text.HostResultD, d.Expr(member.Func.Result)))
	}
	return fmt.Sprintf(text.AddFunction, member.Wire, strings.Join(params, declare.HostListJoiner), strings.Join(results, declare.HostListJoiner), genWrapperName(iface, member))
}
