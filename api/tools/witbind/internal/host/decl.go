package host

import (
	"fmt"
	"slices"
	"strings"

	"github.com/char2cs/crowbar/api/tools/witbind/internal/function"
	"github.com/char2cs/crowbar/api/tools/witbind/internal/model"
	"github.com/char2cs/crowbar/api/tools/witbind/internal/resolve"
	"github.com/char2cs/crowbar/api/tools/witbind/internal/typing"
	"github.com/char2cs/crowbar/api/tools/witbind/internal/writer"
)

const (
	genHostString    = "host.String"
	genHostTypeVar   = "t%s"
	ResVar           = "rt%s"
	genHostAddType   = "\t%[1]s := builder.AddType(%[2]q, %[3]s)\n\t_ = %[1]s\n"
	genHostAddRes    = "\t%[1]s := builder.AddResource(%[2]q, abi.ResourceDtor)\n\t_ = %[1]s\n"
	genHostRecord    = "host.Record{Fields: []host.Field{%s}}"
	genHostField     = "{Name: %q, Type: %s}"
	genHostVariant   = "host.Variant{Cases: []host.Case{%s}}"
	genHostCase      = "{Name: %q}"
	genHostCasePay   = "{Name: %q, Payload: %s}"
	genHostEnum      = "host.Enum{Cases: []string{%s}}"
	genHostFlags     = "host.Flags{Names: []string{%s}}"
	genHostList      = "host.List{Elem: %s}"
	genHostOption    = "host.Option{Inner: %s}"
	genHostResult    = "host.Result{%s}"
	genHostResultOk  = "Ok: %s"
	genHostResultErr = "Err: %s"
	genHostTuple     = "host.Tuple{Types: []host.TypeExpr{%s}}"
	genHostOwn       = "%s.Own()"
	Borrow           = "%s.Borrow()"
	ListJoiner       = ", "
)

type Decl struct {
	w        *writer.Writer
	declared map[*model.Type]bool
}

func NewDecl(w *writer.Writer) *Decl {
	return &Decl{w: w, declared: make(map[*model.Type]bool)}
}

func (d *Decl) declare(
	t *model.Type,
	exportName string,
) {
	t = typing.Resolve(t)
	if d.declared[t] {
		return
	}
	switch t.Kind {
	case model.KindList, model.KindOption, model.KindResult, model.KindTuple, model.KindRecord, model.KindVariant:
		d.declareChildren(t)
	case model.KindOwn, model.KindBorrow:
		d.declare(t.Elem, t.Elem.Name)
		return
	case model.KindPrimitive, model.KindNamed, model.KindAlias, model.KindEnum, model.KindFlags, model.KindResource:
	}
	d.emitNominal(t, exportName)
}

func (d *Decl) declareChildren(t *model.Type) {
	for _, child := range typing.Children(t) {
		resolved := typing.Resolve(child)
		d.declare(resolved, resolved.Name)
	}
}

func (d *Decl) emitNominal(
	t *model.Type,
	exportName string,
) {
	switch t.Kind {
	case model.KindRecord, model.KindVariant, model.KindEnum, model.KindFlags:
		d.declared[t] = true
		d.w.Emitf(genHostAddType, fmt.Sprintf(genHostTypeVar, typing.Key(t)), exportName, d.definition(t))
	case model.KindResource:
		d.declared[t] = true
		d.w.Emitf(genHostAddRes, fmt.Sprintf(ResVar, typing.Key(t)), exportName)
	case model.KindPrimitive, model.KindNamed, model.KindAlias, model.KindList, model.KindOption, model.KindResult, model.KindTuple, model.KindOwn, model.KindBorrow:
		return
	}
}

func (d *Decl) definition(t *model.Type) string {
	switch t.Kind {
	case model.KindRecord:
		return d.recordExpr(t)
	case model.KindVariant:
		return d.variantExpr(t)
	case model.KindEnum:
		return fmt.Sprintf(genHostEnum, genQuoted(t.Labels))
	case model.KindFlags:
		return fmt.Sprintf(genHostFlags, genQuoted(t.Labels))
	case model.KindPrimitive, model.KindNamed, model.KindAlias, model.KindResource, model.KindList, model.KindOption, model.KindResult, model.KindTuple, model.KindOwn, model.KindBorrow:
		return d.Expr(t)
	}
	return d.Expr(t)
}

func genQuoted(labels []string) string {
	quoted := make([]string, 0, len(labels))
	for _, label := range labels {
		quoted = append(quoted, fmt.Sprintf("%q", label))
	}
	return strings.Join(quoted, ListJoiner)
}

func (d *Decl) recordExpr(t *model.Type) string {
	fields := make([]string, 0, len(t.Fields))
	for _, field := range t.Fields {
		fields = append(fields, fmt.Sprintf(genHostField, field.Name, d.Expr(field.Type)))
	}
	return fmt.Sprintf(genHostRecord, strings.Join(fields, ListJoiner))
}

func (d *Decl) variantExpr(t *model.Type) string {
	cases := make([]string, 0, len(t.Cases))
	for _, current := range t.Cases {
		if current.Payload == nil {
			cases = append(cases, fmt.Sprintf(genHostCase, current.Name))
			continue
		}
		cases = append(cases, fmt.Sprintf(genHostCasePay, current.Name, d.Expr(current.Payload)))
	}
	return fmt.Sprintf(genHostVariant, strings.Join(cases, ListJoiner))
}

func (d *Decl) Expr(t *model.Type) string {
	t = typing.Resolve(t)
	switch t.Kind {
	case model.KindPrimitive:
		return genHostPrimitive(t.Name)
	case model.KindList:
		return fmt.Sprintf(genHostList, d.Expr(t.Elem))
	case model.KindOption:
		return fmt.Sprintf(genHostOption, d.Expr(t.Elem))
	case model.KindResult:
		return d.resultExpr(t)
	case model.KindTuple:
		return fmt.Sprintf(genHostTuple, d.exprs(t.Elems))
	case model.KindOwn:
		return fmt.Sprintf(genHostOwn, fmt.Sprintf(ResVar, typing.Key(t.Elem)))
	case model.KindBorrow:
		return fmt.Sprintf(Borrow, fmt.Sprintf(ResVar, typing.Key(t.Elem)))
	case model.KindNamed, model.KindAlias, model.KindRecord, model.KindVariant, model.KindEnum, model.KindFlags, model.KindResource:
		return fmt.Sprintf(genHostTypeVar, typing.Key(t))
	}
	return fmt.Sprintf(genHostTypeVar, typing.Key(t))
}

func (d *Decl) exprs(types []*model.Type) string {
	parts := make([]string, 0, len(types))
	for _, current := range types {
		parts = append(parts, d.Expr(current))
	}
	return strings.Join(parts, ListJoiner)
}

func (d *Decl) resultExpr(t *model.Type) string {
	var sides []string
	if t.Ok != nil {
		sides = append(sides, fmt.Sprintf(genHostResultOk, d.Expr(t.Ok)))
	}
	if t.Err != nil {
		sides = append(sides, fmt.Sprintf(genHostResultErr, d.Expr(t.Err)))
	}
	return fmt.Sprintf(genHostResult, strings.Join(sides, ListJoiner))
}

func genHostPrimitive(name string) string {
	if prim, found := typing.PrimOf(name); found {
		return prim.Host
	}
	return genHostString
}

func (d *Decl) DeclareInterface(iface *model.Interface) {
	for _, use := range iface.Uses {
		index := slices.IndexFunc(use.From.Types, func(candidate *model.Type) bool {
			return candidate.Name == use.Name
		})
		if index >= 0 {
			d.declare(use.From.Types[index], resolve.UseName(use))
		}
	}
	for _, definition := range iface.Types {
		d.declare(definition, definition.Name)
	}
	for _, member := range function.FuncsOf(iface) {
		d.declareFunc(member)
	}
}

func (d *Decl) declareFunc(member function.Func) {
	for _, current := range function.ParamTypes(member) {
		resolved := typing.Resolve(current)
		d.declare(resolved, resolved.Name)
	}
	if member.Func.Result != nil {
		resolved := typing.Resolve(member.Func.Result)
		d.declare(resolved, resolved.Name)
	}
}
