package witbind

import (
	"fmt"
	"strings"
)

const (
	genSharedInterface = "types"
	genUnitType        = "Unit"
	genUnitKey         = "Unit"
	genOptionNone      = "none"
	genOptionSome      = "some"
	genResultOk        = "ok"
	genResultErr       = "error"
)

func genResolve(t *WitType) *WitType {
	for t.Kind == WitKindAlias {
		t = t.Elem
	}
	return t
}

func genCasesOf(t *WitType) (cases []genCase) {
	switch t.Kind {
	case WitKindOption:
		return []genCase{{Name: genOptionNone}, {Name: genOptionSome, Payload: t.Elem}}
	case WitKindResult:
		return []genCase{{Name: genResultOk, Payload: t.Ok}, {Name: genResultErr, Payload: t.Err}}
	case WitKindVariant:
		for _, current := range t.Cases {
			cases = append(cases, genCase(current))
		}
	case WitKindPrimitive, WitKindNamed, WitKindAlias, WitKindRecord, WitKindEnum, WitKindFlags, WitKindResource, WitKindList, WitKindTuple, WitKindOwn, WitKindBorrow:
		return nil
	}
	return cases
}

func genChildren(t *WitType) (children []*WitType) {
	switch t.Kind {
	case WitKindList, WitKindOption:
		return []*WitType{t.Elem}
	case WitKindTuple:
		return t.Elems
	case WitKindRecord:
		for _, field := range t.Fields {
			children = append(children, field.Type)
		}
	case WitKindResult, WitKindVariant:
		return genPayloads(genCasesOf(t))
	case WitKindPrimitive, WitKindNamed, WitKindAlias, WitKindEnum, WitKindFlags, WitKindResource, WitKindOwn, WitKindBorrow:
		return nil
	}
	return children
}

func genGoType(t *WitType) string {
	t = genResolve(t)
	switch t.Kind {
	case WitKindPrimitive:
		return genPrimitiveGo(t.Name)
	case WitKindList:
		return "[]" + genGoType(t.Elem)
	case WitKindOption:
		return "*" + genGoType(t.Elem)
	case WitKindResult:
		return fmt.Sprintf("Result[%s, %s]", genGoPayload(t.Ok), genGoPayload(t.Err))
	case WitKindTuple:
		return fmt.Sprintf("Tuple%d[%s]", len(t.Elems), strings.Join(genGoTypes(t.Elems), ", "))
	case WitKindOwn, WitKindBorrow:
		return genTypeName(t.Elem)
	case WitKindNamed, WitKindAlias, WitKindRecord, WitKindVariant, WitKindEnum, WitKindFlags, WitKindResource:
		return genTypeName(t)
	}
	return genTypeName(t)
}

func genGoTypes(types []*WitType) (names []string) {
	for _, current := range types {
		names = append(names, genGoType(current))
	}
	return names
}

func genGoPayload(t *WitType) string {
	if t == nil {
		return genUnitType
	}
	return genGoType(t)
}

func genPrimitiveGo(name string) string {
	if prim, found := genPrimOf(name); found {
		return prim.Go
	}
	return name
}

func genKey(t *WitType) string {
	t = genResolve(t)
	switch t.Kind {
	case WitKindPrimitive:
		return genTypeName(t)
	case WitKindList:
		return "List" + genKey(t.Elem)
	case WitKindOption:
		return "Opt" + genKey(t.Elem)
	case WitKindResult:
		return "Res" + genPayloadKey(t.Ok) + "Or" + genPayloadKey(t.Err)
	case WitKindTuple:
		return fmt.Sprintf("Tup%d%s", len(t.Elems), strings.Join(genKeys(t.Elems), ""))
	case WitKindOwn:
		return "Own" + genTypeName(t.Elem)
	case WitKindBorrow:
		return "Borrow" + genTypeName(t.Elem)
	case WitKindNamed, WitKindAlias, WitKindRecord, WitKindVariant, WitKindEnum, WitKindFlags, WitKindResource:
		return genTypeName(t)
	}
	return genTypeName(t)
}

func genKeys(types []*WitType) (keys []string) {
	for _, current := range types {
		keys = append(keys, genKey(current))
	}
	return keys
}

func genPayloadKey(t *WitType) string {
	if t == nil {
		return genUnitKey
	}
	return genKey(t)
}

func genTypeName(t *WitType) string {
	if t.Interface == nil || t.Interface.Name == genSharedInterface {
		return genExported(t.Name)
	}
	return genExported(t.Interface.Name) + genExported(t.Name)
}

func genPayloads(cases []genCase) (payloads []*WitType) {
	for _, current := range cases {
		if current.Payload != nil {
			payloads = append(payloads, current.Payload)
		}
	}
	return payloads
}
