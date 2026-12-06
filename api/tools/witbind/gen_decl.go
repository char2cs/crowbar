package witbind

import (
	"fmt"
	"strings"
)

const (
	genDeclRecord    = "type %s struct {\n%s}\n\n"
	genDeclField     = "\t%s %s\n"
	genDeclSealed    = "type %[1]s interface{ is%[1]s() }\n\n"
	genDeclCase      = "type %[1]s struct{%[2]s}\n\nfunc (%[1]s) is%[3]s() {}\n\n"
	genDeclCaseValue = " Value %s "
	genDeclEnum      = "type %s uint32\n\nconst (\n%s)\n\n"
	genDeclEnumFirst = "\t%s %s = iota\n"
	genDeclEnumNext  = "\t%s\n"
	genDeclFlags     = "type %s uint32\n\nconst (\n%s)\n\n"
	genDeclFlagFirst = "\t%s %s = 1 << iota\n"
	genDeclFlagNext  = "\t%s\n"
	genDeclResource  = "type %s interface {\n%s\tDrop(ctx context.Context) error\n}\n\n"
	genDeclMethod    = "\t%s\n"
)

func genEmitTypes(
	w *genWriter,
	iface *WitInterface,
) {
	for _, definition := range iface.Types {
		switch definition.Kind {
		case WitKindRecord:
			w.raw(genDeclRecordOf(definition))
		case WitKindVariant:
			w.raw(genDeclVariantOf(definition))
		case WitKindEnum:
			w.raw(genDeclLabelsOf(definition, genDeclEnum, genDeclEnumFirst, genDeclEnumNext))
		case WitKindFlags:
			w.raw(genDeclLabelsOf(definition, genDeclFlags, genDeclFlagFirst, genDeclFlagNext))
		case WitKindResource:
			w.raw(genDeclResourceOf(definition))
		case WitKindPrimitive, WitKindNamed, WitKindAlias, WitKindList, WitKindOption, WitKindResult, WitKindTuple, WitKindOwn, WitKindBorrow:
			continue
		}
	}
}

func genDeclRecordOf(definition *WitType) string {
	var fields strings.Builder
	for _, field := range definition.Fields {
		fmt.Fprintf(&fields, genDeclField, genExported(field.Name), genGoType(field.Type))
	}
	return fmt.Sprintf(genDeclRecord, genTypeName(definition), fields.String())
}

func genDeclVariantOf(definition *WitType) string {
	name := genTypeName(definition)
	var builder strings.Builder
	fmt.Fprintf(&builder, genDeclSealed, name)
	for _, current := range definition.Cases {
		body := ""
		if current.Payload != nil {
			body = fmt.Sprintf(genDeclCaseValue, genGoType(current.Payload))
		}
		caseName := name + genExported(current.Name)
		fmt.Fprintf(&builder, genDeclCase, caseName, body, name)
	}
	return builder.String()
}

func genDeclLabelsOf(
	definition *WitType,
	layout string,
	first string,
	next string,
) string {
	name := genTypeName(definition)
	var labels strings.Builder
	for index, label := range definition.Labels {
		constant := name + genExported(label)
		if index == 0 {
			fmt.Fprintf(&labels, first, constant, name)
			continue
		}
		fmt.Fprintf(&labels, next, constant)
	}
	return fmt.Sprintf(layout, name, labels.String())
}

func genDeclResourceOf(definition *WitType) string {
	var methods strings.Builder
	for _, method := range definition.Methods {
		if method.Kind != WitFuncMethod {
			continue
		}
		member := genMethodOf(definition, method)
		fmt.Fprintf(&methods, genDeclMethod, genSignatureOf(member))
	}
	return fmt.Sprintf(genDeclResource, genTypeName(definition), methods.String())
}

func genSignatureOf(member genFunc) string {
	params := []string{"ctx context.Context"}
	for _, param := range member.Func.Params {
		params = append(params, genLocal(param.Name)+" "+genGoType(param.Type))
	}
	results := "error"
	if member.Func.Result != nil {
		results = fmt.Sprintf("(%s, error)", genGoType(member.Func.Result))
	}
	return fmt.Sprintf("%s(%s) %s", member.Go, strings.Join(params, ", "), results)
}
