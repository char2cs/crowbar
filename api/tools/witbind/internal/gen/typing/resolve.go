package typing

import (
	"fmt"
	"strings"

	"github.com/char2cs/crowbar/api/tools/witbind/internal/wit/kind"

	"github.com/char2cs/crowbar/api/tools/witbind/internal/wit/model"
)

const (
	genSharedInterface = "types"
	genUnitGo          = AbiPackage + ".Unit"
	genResultGo        = AbiPackage + ".Result[%s, %s]"
	genTupleGo         = AbiPackage + ".Tuple%d[%s]"
	genUnitKey         = "Unit"
	genOptionNone      = "none"
	genOptionSome      = "some"
	genResultOk        = "ok"
	genResultErr       = "error"
)

func Resolve(t *model.Type) *model.Type {
	for t.Kind == kind.Alias {
		t = t.Elem
	}
	return t
}

func CasesOf(t *model.Type) (cases []Case) {
	switch t.Kind {
	case kind.Option:
		return []Case{{Name: genOptionNone}, {Name: genOptionSome, Payload: t.Elem}}
	case kind.Result:
		return []Case{{Name: genResultOk, Payload: t.Ok}, {Name: genResultErr, Payload: t.Err}}
	case kind.Variant:
		for _, current := range t.Cases {
			cases = append(cases, Case(current))
		}
	case kind.Primitive, kind.Named, kind.Alias, kind.Record, kind.Enum, kind.Flags, kind.Resource, kind.List, kind.Tuple, kind.Own, kind.Borrow:
		return nil
	}
	return cases
}

func Children(t *model.Type) (children []*model.Type) {
	switch t.Kind {
	case kind.List, kind.Option:
		return []*model.Type{t.Elem}
	case kind.Tuple:
		return t.Elems
	case kind.Record:
		for _, field := range t.Fields {
			children = append(children, field.Type)
		}
	case kind.Result, kind.Variant:
		return genPayloads(CasesOf(t))
	case kind.Primitive, kind.Named, kind.Alias, kind.Enum, kind.Flags, kind.Resource, kind.Own, kind.Borrow:
		return nil
	}
	return children
}

func GoType(
	q Qual,
	t *model.Type,
) string {
	t = Resolve(t)
	switch t.Kind {
	case kind.Primitive:
		return genPrimitiveGo(t.Name)
	case kind.List:
		return "[]" + GoType(q, t.Elem)
	case kind.Option:
		return "*" + GoType(q, t.Elem)
	case kind.Result:
		return fmt.Sprintf(genResultGo, genGoPayload(q, t.Ok), genGoPayload(q, t.Err))
	case kind.Tuple:
		return fmt.Sprintf(genTupleGo, len(t.Elems), strings.Join(genGoTypes(q, t.Elems), ", "))
	case kind.Own, kind.Borrow:
		return q.Name(t.Elem)
	case kind.Named, kind.Alias, kind.Record, kind.Variant, kind.Enum, kind.Flags, kind.Resource:
		return q.Name(t)
	}
	return q.Name(t)
}

func genGoTypes(
	q Qual,
	types []*model.Type,
) (names []string) {
	for _, current := range types {
		names = append(names, GoType(q, current))
	}
	return names
}

func genGoPayload(
	q Qual,
	t *model.Type,
) string {
	if t == nil {
		return genUnitGo
	}
	return GoType(q, t)
}

func genPrimitiveGo(name string) string {
	if prim, found := PrimOf(name); found {
		return prim.Go
	}
	return name
}

func Key(t *model.Type) string {
	t = Resolve(t)
	switch t.Kind {
	case kind.Primitive:
		return KeyName(t)
	case kind.List:
		return "List" + Key(t.Elem)
	case kind.Option:
		return "Opt" + Key(t.Elem)
	case kind.Result:
		return "Res" + genPayloadKey(t.Ok) + "Or" + genPayloadKey(t.Err)
	case kind.Tuple:
		return fmt.Sprintf("Tup%d%s", len(t.Elems), strings.Join(genKeys(t.Elems), ""))
	case kind.Own:
		return "Own" + KeyName(t.Elem)
	case kind.Borrow:
		return "Borrow" + KeyName(t.Elem)
	case kind.Named, kind.Alias, kind.Record, kind.Variant, kind.Enum, kind.Flags, kind.Resource:
		return KeyName(t)
	}
	return KeyName(t)
}

func genKeys(types []*model.Type) (keys []string) {
	for _, current := range types {
		keys = append(keys, Key(current))
	}
	return keys
}

func genPayloadKey(t *model.Type) string {
	if t == nil {
		return genUnitKey
	}
	return Key(t)
}

func KeyName(t *model.Type) string {
	if t.Interface == nil || t.Interface.Name == genSharedInterface {
		return Exported(t.Name)
	}
	return Exported(t.Interface.Name) + Exported(t.Name)
}

func genPayloads(cases []Case) (payloads []*model.Type) {
	for _, current := range cases {
		if current.Payload != nil {
			payloads = append(payloads, current.Payload)
		}
	}
	return payloads
}
