package typing

import (
	"fmt"
	"strings"

	"github.com/char2cs/crowbar/api/tools/witbind/internal/model"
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
	for t.Kind == model.KindAlias {
		t = t.Elem
	}
	return t
}

func CasesOf(t *model.Type) (cases []Case) {
	switch t.Kind {
	case model.KindOption:
		return []Case{{Name: genOptionNone}, {Name: genOptionSome, Payload: t.Elem}}
	case model.KindResult:
		return []Case{{Name: genResultOk, Payload: t.Ok}, {Name: genResultErr, Payload: t.Err}}
	case model.KindVariant:
		for _, current := range t.Cases {
			cases = append(cases, Case(current))
		}
	case model.KindPrimitive, model.KindNamed, model.KindAlias, model.KindRecord, model.KindEnum, model.KindFlags, model.KindResource, model.KindList, model.KindTuple, model.KindOwn, model.KindBorrow:
		return nil
	}
	return cases
}

func Children(t *model.Type) (children []*model.Type) {
	switch t.Kind {
	case model.KindList, model.KindOption:
		return []*model.Type{t.Elem}
	case model.KindTuple:
		return t.Elems
	case model.KindRecord:
		for _, field := range t.Fields {
			children = append(children, field.Type)
		}
	case model.KindResult, model.KindVariant:
		return genPayloads(CasesOf(t))
	case model.KindPrimitive, model.KindNamed, model.KindAlias, model.KindEnum, model.KindFlags, model.KindResource, model.KindOwn, model.KindBorrow:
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
	case model.KindPrimitive:
		return genPrimitiveGo(t.Name)
	case model.KindList:
		return "[]" + GoType(q, t.Elem)
	case model.KindOption:
		return "*" + GoType(q, t.Elem)
	case model.KindResult:
		return fmt.Sprintf(genResultGo, genGoPayload(q, t.Ok), genGoPayload(q, t.Err))
	case model.KindTuple:
		return fmt.Sprintf(genTupleGo, len(t.Elems), strings.Join(genGoTypes(q, t.Elems), ", "))
	case model.KindOwn, model.KindBorrow:
		return q.Name(t.Elem)
	case model.KindNamed, model.KindAlias, model.KindRecord, model.KindVariant, model.KindEnum, model.KindFlags, model.KindResource:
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
	case model.KindPrimitive:
		return KeyName(t)
	case model.KindList:
		return "List" + Key(t.Elem)
	case model.KindOption:
		return "Opt" + Key(t.Elem)
	case model.KindResult:
		return "Res" + genPayloadKey(t.Ok) + "Or" + genPayloadKey(t.Err)
	case model.KindTuple:
		return fmt.Sprintf("Tup%d%s", len(t.Elems), strings.Join(genKeys(t.Elems), ""))
	case model.KindOwn:
		return "Own" + KeyName(t.Elem)
	case model.KindBorrow:
		return "Borrow" + KeyName(t.Elem)
	case model.KindNamed, model.KindAlias, model.KindRecord, model.KindVariant, model.KindEnum, model.KindFlags, model.KindResource:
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
