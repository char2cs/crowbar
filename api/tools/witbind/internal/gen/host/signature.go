package host

import (
	"fmt"
	"strings"

	"github.com/char2cs/crowbar/api/tools/witbind/internal/wit/kind"

	"github.com/char2cs/crowbar/api/tools/witbind/internal/gen/function"
	"github.com/char2cs/crowbar/api/tools/witbind/internal/gen/typing"
	"github.com/char2cs/crowbar/api/tools/witbind/internal/gen/writer"
	"github.com/char2cs/crowbar/api/tools/witbind/internal/wit/model"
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
	Method           = "\t%s\n"
)

func EmitTypes(
	w *writer.Writer,
	q typing.Qual,
	iface *model.Interface,
) {
	for _, definition := range iface.Types {
		switch definition.Kind {
		case kind.Record:
			w.Raw(genDeclRecordOf(q, definition))
		case kind.Variant:
			w.Raw(genDeclVariantOf(q, definition))
		case kind.Enum:
			w.Raw(genDeclLabelsOf(q, definition, genDeclEnum, genDeclEnumFirst, genDeclEnumNext))
		case kind.Flags:
			w.Raw(genDeclLabelsOf(q, definition, genDeclFlags, genDeclFlagFirst, genDeclFlagNext))
		case kind.Resource:
			w.Raw(genDeclResourceOf(q, definition))
		case kind.Primitive, kind.Named, kind.Alias, kind.List, kind.Option, kind.Result, kind.Tuple, kind.Own, kind.Borrow:
			continue
		}
	}
}

func genDeclRecordOf(
	q typing.Qual,
	definition *model.Type,
) string {
	var fields strings.Builder
	for _, field := range definition.Fields {
		fmt.Fprintf(&fields, genDeclField, typing.Exported(field.Name), typing.GoType(q, field.Type))
	}
	return fmt.Sprintf(genDeclRecord, q.Name(definition), fields.String())
}

func genDeclVariantOf(
	q typing.Qual,
	definition *model.Type,
) string {
	name := q.Name(definition)
	var builder strings.Builder
	fmt.Fprintf(&builder, genDeclSealed, name)
	for _, current := range definition.Cases {
		body := ""
		if current.Payload != nil {
			body = fmt.Sprintf(genDeclCaseValue, typing.GoType(q, current.Payload))
		}
		caseName := name + typing.Exported(current.Name)
		fmt.Fprintf(&builder, genDeclCase, caseName, body, name)
	}
	return builder.String()
}

func genDeclLabelsOf(
	q typing.Qual,
	definition *model.Type,
	layout string,
	first string,
	next string,
) string {
	name := q.Name(definition)
	var labels strings.Builder
	for index, label := range definition.Labels {
		constant := name + typing.Exported(label)
		if index == 0 {
			fmt.Fprintf(&labels, first, constant, name)
			continue
		}
		fmt.Fprintf(&labels, next, constant)
	}
	return fmt.Sprintf(layout, name, labels.String())
}

func genDeclResourceOf(
	q typing.Qual,
	definition *model.Type,
) string {
	var methods strings.Builder
	for _, method := range definition.Methods {
		if method.Kind != kind.Method {
			continue
		}
		member := function.MethodOf(definition, method)
		fmt.Fprintf(&methods, Method, SignatureOf(q, member))
	}
	return fmt.Sprintf(genDeclResource, q.Name(definition), methods.String())
}

func SignatureOf(
	q typing.Qual,
	member function.Func,
) string {
	params := []string{"ctx context.Context"}
	for _, param := range member.Func.Params {
		params = append(params, typing.Local(param.Name)+" "+typing.GoType(q, param.Type))
	}
	results := "error"
	if member.Func.Result != nil {
		results = fmt.Sprintf("(%s, error)", typing.GoType(q, member.Func.Result))
	}
	return fmt.Sprintf("%s(%s) %s", member.Go, strings.Join(params, ", "), results)
}
