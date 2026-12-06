package witbind

import (
	"fmt"
	"strings"
)

const (
	genHostString     = "host.String"
	genHostTypeVar    = "t%s"
	genHostResVar     = "rt%s"
	genHostAddType    = "\t%[1]s := builder.AddType(%[2]q, %[3]s)\n\t_ = %[1]s\n"
	genHostAddRes     = "\t%[1]s := builder.AddResource(%[2]q, resourceDtor)\n\t_ = %[1]s\n"
	genHostRecord     = "host.Record{Fields: []host.Field{%s}}"
	genHostField      = "{Name: %q, Type: %s}"
	genHostVariant    = "host.Variant{Cases: []host.Case{%s}}"
	genHostCase       = "{Name: %q}"
	genHostCasePay    = "{Name: %q, Payload: %s}"
	genHostEnum       = "host.Enum{Cases: []string{%s}}"
	genHostFlags      = "host.Flags{Names: []string{%s}}"
	genHostList       = "host.List{Elem: %s}"
	genHostOption     = "host.Option{Inner: %s}"
	genHostResult     = "host.Result{%s}"
	genHostResultOk   = "Ok: %s"
	genHostResultErr  = "Err: %s"
	genHostTuple      = "host.Tuple{Types: []host.TypeExpr{%s}}"
	genHostOwn        = "%s.Own()"
	genHostBorrow     = "%s.Borrow()"
	genHostListJoiner = ", "
)

type genHostDecl struct {
	w        *genWriter
	declared map[*WitType]bool
}

func newGenHostDecl(w *genWriter) *genHostDecl {
	return &genHostDecl{w: w, declared: make(map[*WitType]bool)}
}

func (d *genHostDecl) declare(
	t *WitType,
	exportName string,
) {
	t = genResolve(t)
	if d.declared[t] {
		return
	}
	switch t.Kind {
	case WitKindList, WitKindOption, WitKindResult, WitKindTuple, WitKindRecord, WitKindVariant:
		d.declareChildren(t)
	case WitKindOwn, WitKindBorrow:
		d.declare(t.Elem, t.Elem.Name)
		return
	case WitKindPrimitive, WitKindNamed, WitKindAlias, WitKindEnum, WitKindFlags, WitKindResource:
	}
	d.emitNominal(t, exportName)
}

func (d *genHostDecl) declareChildren(t *WitType) {
	for _, child := range genChildren(t) {
		resolved := genResolve(child)
		d.declare(resolved, resolved.Name)
	}
}

func (d *genHostDecl) emitNominal(
	t *WitType,
	exportName string,
) {
	switch t.Kind {
	case WitKindRecord, WitKindVariant, WitKindEnum, WitKindFlags:
		d.declared[t] = true
		d.w.emitf(genHostAddType, fmt.Sprintf(genHostTypeVar, genKey(t)), exportName, d.definition(t))
	case WitKindResource:
		d.declared[t] = true
		d.w.emitf(genHostAddRes, fmt.Sprintf(genHostResVar, genKey(t)), exportName)
	case WitKindPrimitive, WitKindNamed, WitKindAlias, WitKindList, WitKindOption, WitKindResult, WitKindTuple, WitKindOwn, WitKindBorrow:
		return
	}
}

func (d *genHostDecl) definition(t *WitType) string {
	switch t.Kind {
	case WitKindRecord:
		return d.recordExpr(t)
	case WitKindVariant:
		return d.variantExpr(t)
	case WitKindEnum:
		return fmt.Sprintf(genHostEnum, genQuoted(t.Labels))
	case WitKindFlags:
		return fmt.Sprintf(genHostFlags, genQuoted(t.Labels))
	case WitKindPrimitive, WitKindNamed, WitKindAlias, WitKindResource, WitKindList, WitKindOption, WitKindResult, WitKindTuple, WitKindOwn, WitKindBorrow:
		return d.expr(t)
	}
	return d.expr(t)
}

func genQuoted(labels []string) string {
	quoted := make([]string, 0, len(labels))
	for _, label := range labels {
		quoted = append(quoted, fmt.Sprintf("%q", label))
	}
	return strings.Join(quoted, genHostListJoiner)
}

func (d *genHostDecl) recordExpr(t *WitType) string {
	fields := make([]string, 0, len(t.Fields))
	for _, field := range t.Fields {
		fields = append(fields, fmt.Sprintf(genHostField, field.Name, d.expr(field.Type)))
	}
	return fmt.Sprintf(genHostRecord, strings.Join(fields, genHostListJoiner))
}

func (d *genHostDecl) variantExpr(t *WitType) string {
	cases := make([]string, 0, len(t.Cases))
	for _, current := range t.Cases {
		if current.Payload == nil {
			cases = append(cases, fmt.Sprintf(genHostCase, current.Name))
			continue
		}
		cases = append(cases, fmt.Sprintf(genHostCasePay, current.Name, d.expr(current.Payload)))
	}
	return fmt.Sprintf(genHostVariant, strings.Join(cases, genHostListJoiner))
}

func (d *genHostDecl) expr(t *WitType) string {
	t = genResolve(t)
	switch t.Kind {
	case WitKindPrimitive:
		return genHostPrimitive(t.Name)
	case WitKindList:
		return fmt.Sprintf(genHostList, d.expr(t.Elem))
	case WitKindOption:
		return fmt.Sprintf(genHostOption, d.expr(t.Elem))
	case WitKindResult:
		return d.resultExpr(t)
	case WitKindTuple:
		return fmt.Sprintf(genHostTuple, d.exprs(t.Elems))
	case WitKindOwn:
		return fmt.Sprintf(genHostOwn, fmt.Sprintf(genHostResVar, genKey(t.Elem)))
	case WitKindBorrow:
		return fmt.Sprintf(genHostBorrow, fmt.Sprintf(genHostResVar, genKey(t.Elem)))
	case WitKindNamed, WitKindAlias, WitKindRecord, WitKindVariant, WitKindEnum, WitKindFlags, WitKindResource:
		return fmt.Sprintf(genHostTypeVar, genKey(t))
	}
	return fmt.Sprintf(genHostTypeVar, genKey(t))
}

func (d *genHostDecl) exprs(types []*WitType) string {
	parts := make([]string, 0, len(types))
	for _, current := range types {
		parts = append(parts, d.expr(current))
	}
	return strings.Join(parts, genHostListJoiner)
}

func (d *genHostDecl) resultExpr(t *WitType) string {
	var sides []string
	if t.Ok != nil {
		sides = append(sides, fmt.Sprintf(genHostResultOk, d.expr(t.Ok)))
	}
	if t.Err != nil {
		sides = append(sides, fmt.Sprintf(genHostResultErr, d.expr(t.Err)))
	}
	return fmt.Sprintf(genHostResult, strings.Join(sides, genHostListJoiner))
}

func genHostPrimitive(name string) string {
	if prim, found := genPrimOf(name); found {
		return prim.Host
	}
	return genHostString
}
