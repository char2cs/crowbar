package declare

import (
	"fmt"
	"slices"
	"strings"

	"github.com/char2cs/crowbar/api/tools/witbind/internal/gen/callable"
	"github.com/char2cs/crowbar/api/tools/witbind/internal/gen/gotype"
	"github.com/char2cs/crowbar/api/tools/witbind/internal/gen/write"
	"github.com/char2cs/crowbar/api/tools/witbind/internal/wit/kind"
	"github.com/char2cs/crowbar/api/tools/witbind/internal/wit/model"
)

const (
	genHostString    = "host.String"
	genHostTypeVar   = "t%s"
	HostResVar       = "rt%s"
	genHostAddType   = "\t%[1]s := builder.AddType(%[2]q, %[3]s)\n\t_ = %[1]s\n"
	genHostAddRes    = "\t%[1]s := builder.AddResource(%[2]q, resourceDtor)\n\t_ = %[1]s\n"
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
	HostBorrow       = "%s.Borrow()"
	HostListJoiner   = ", "
)

type HostDecl struct {
	w        *write.Emitter
	declared map[*model.Type]bool
}

func NewHostDecl(w *write.Emitter) *HostDecl {
	return &HostDecl{w: w, declared: make(map[*model.Type]bool)}
}

func (d *HostDecl) declare(
	t *model.Type,
	exportName string,
) {
	t = gotype.Resolve(t)
	if d.declared[t] {
		return
	}
	switch t.Kind {
	case kind.List, kind.Option, kind.Result, kind.Tuple, kind.Record, kind.Variant:
		d.declareChildren(t)
	case kind.Own, kind.Borrow:
		d.declare(t.Elem, t.Elem.Name)
		return
	case kind.Primitive, kind.Named, kind.Alias, kind.Enum, kind.Flags, kind.Resource:
	}
	d.emitNominal(t, exportName)
}

func (d *HostDecl) declareChildren(t *model.Type) {
	for _, child := range gotype.Children(t) {
		resolved := gotype.Resolve(child)
		d.declare(resolved, resolved.Name)
	}
}

func (d *HostDecl) emitNominal(
	t *model.Type,
	exportName string,
) {
	switch t.Kind {
	case kind.Record, kind.Variant, kind.Enum, kind.Flags:
		d.declared[t] = true
		d.w.Emitf(genHostAddType, fmt.Sprintf(genHostTypeVar, gotype.Key(t)), exportName, d.definition(t))
	case kind.Resource:
		d.declared[t] = true
		d.w.Emitf(genHostAddRes, fmt.Sprintf(HostResVar, gotype.Key(t)), exportName)
	case kind.Primitive, kind.Named, kind.Alias, kind.List, kind.Option, kind.Result, kind.Tuple, kind.Own, kind.Borrow:
		return
	}
}

func (d *HostDecl) definition(t *model.Type) string {
	switch t.Kind {
	case kind.Record:
		return d.recordExpr(t)
	case kind.Variant:
		return d.variantExpr(t)
	case kind.Enum:
		return fmt.Sprintf(genHostEnum, genQuoted(t.Labels))
	case kind.Flags:
		return fmt.Sprintf(genHostFlags, genQuoted(t.Labels))
	case kind.Primitive, kind.Named, kind.Alias, kind.Resource, kind.List, kind.Option, kind.Result, kind.Tuple, kind.Own, kind.Borrow:
		return d.Expr(t)
	}
	return d.Expr(t)
}

func genQuoted(labels []string) string {
	quoted := make([]string, 0, len(labels))
	for _, label := range labels {
		quoted = append(quoted, fmt.Sprintf("%q", label))
	}
	return strings.Join(quoted, HostListJoiner)
}

func (d *HostDecl) recordExpr(t *model.Type) string {
	fields := make([]string, 0, len(t.Fields))
	for _, field := range t.Fields {
		fields = append(fields, fmt.Sprintf(genHostField, field.Name, d.Expr(field.Type)))
	}
	return fmt.Sprintf(genHostRecord, strings.Join(fields, HostListJoiner))
}

func (d *HostDecl) variantExpr(t *model.Type) string {
	cases := make([]string, 0, len(t.Cases))
	for _, current := range t.Cases {
		if current.Payload == nil {
			cases = append(cases, fmt.Sprintf(genHostCase, current.Name))
			continue
		}
		cases = append(cases, fmt.Sprintf(genHostCasePay, current.Name, d.Expr(current.Payload)))
	}
	return fmt.Sprintf(genHostVariant, strings.Join(cases, HostListJoiner))
}

func (d *HostDecl) Expr(t *model.Type) string {
	t = gotype.Resolve(t)
	switch t.Kind {
	case kind.Primitive:
		return genHostPrimitive(t.Name)
	case kind.List:
		return fmt.Sprintf(genHostList, d.Expr(t.Elem))
	case kind.Option:
		return fmt.Sprintf(genHostOption, d.Expr(t.Elem))
	case kind.Result:
		return d.resultExpr(t)
	case kind.Tuple:
		return fmt.Sprintf(genHostTuple, d.exprs(t.Elems))
	case kind.Own:
		return fmt.Sprintf(genHostOwn, fmt.Sprintf(HostResVar, gotype.Key(t.Elem)))
	case kind.Borrow:
		return fmt.Sprintf(HostBorrow, fmt.Sprintf(HostResVar, gotype.Key(t.Elem)))
	case kind.Named, kind.Alias, kind.Record, kind.Variant, kind.Enum, kind.Flags, kind.Resource:
		return fmt.Sprintf(genHostTypeVar, gotype.Key(t))
	}
	return fmt.Sprintf(genHostTypeVar, gotype.Key(t))
}

func (d *HostDecl) exprs(types []*model.Type) string {
	parts := make([]string, 0, len(types))
	for _, current := range types {
		parts = append(parts, d.Expr(current))
	}
	return strings.Join(parts, HostListJoiner)
}

func (d *HostDecl) resultExpr(t *model.Type) string {
	var sides []string
	if t.Ok != nil {
		sides = append(sides, fmt.Sprintf(genHostResultOk, d.Expr(t.Ok)))
	}
	if t.Err != nil {
		sides = append(sides, fmt.Sprintf(genHostResultErr, d.Expr(t.Err)))
	}
	return fmt.Sprintf(genHostResult, strings.Join(sides, HostListJoiner))
}

func genHostPrimitive(name string) string {
	if prim, found := gotype.PrimOf(name); found {
		return prim.Host
	}
	return genHostString
}

func (d *HostDecl) DeclareInterface(iface *model.Interface) {
	for _, use := range iface.Uses {
		index := slices.IndexFunc(use.From.Types, func(candidate *model.Type) bool {
			return candidate.Name == use.Name
		})
		if index >= 0 {
			d.declare(use.From.Types[index], use.LocalName())
		}
	}
	for _, definition := range iface.Types {
		d.declare(definition, definition.Name)
	}
	for _, member := range callable.FuncsOf(iface) {
		d.declareFunc(member)
	}
}

func (d *HostDecl) declareFunc(member callable.Func) {
	for _, current := range callable.ParamTypes(member) {
		resolved := gotype.Resolve(current)
		d.declare(resolved, resolved.Name)
	}
	if member.Func.Result != nil {
		resolved := gotype.Resolve(member.Func.Result)
		d.declare(resolved, resolved.Name)
	}
}
