package declare

import (
	"fmt"
	"strings"

	"github.com/char2cs/crowbar/api/tools/witbind/internal/gen/callable"
	"github.com/char2cs/crowbar/api/tools/witbind/internal/gen/gotype"
	"github.com/char2cs/crowbar/api/tools/witbind/internal/gen/write"
	"github.com/char2cs/crowbar/api/tools/witbind/internal/wit/kind"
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
	DeclMethod       = "\t%s\n"
)

func EmitTypes(
	w *write.Emitter,
	iface *model.Interface,
) {
	for _, definition := range iface.Types {
		switch definition.Kind {
		case kind.Record:
			w.Raw(genDeclRecordOf(definition))
		case kind.Variant:
			w.Raw(genDeclVariantOf(definition))
		case kind.Enum:
			w.Raw(genDeclLabelsOf(definition, genDeclEnum, genDeclEnumFirst, genDeclEnumNext))
		case kind.Flags:
			w.Raw(genDeclLabelsOf(definition, genDeclFlags, genDeclFlagFirst, genDeclFlagNext))
		case kind.Resource:
			w.Raw(genDeclResourceOf(definition))
		case kind.Primitive, kind.Named, kind.Alias, kind.List, kind.Option, kind.Result, kind.Tuple, kind.Own, kind.Borrow:
			continue
		}
	}
}

func genDeclRecordOf(definition *model.Type) string {
	var fields strings.Builder
	for _, field := range definition.Fields {
		fmt.Fprintf(&fields, genDeclField, gotype.Exported(field.Name), gotype.GoType(field.Type))
	}
	return fmt.Sprintf(genDeclRecord, gotype.TypeName(definition), fields.String())
}

func genDeclVariantOf(definition *model.Type) string {
	name := gotype.TypeName(definition)
	var builder strings.Builder
	fmt.Fprintf(&builder, genDeclSealed, name)
	for _, current := range definition.Cases {
		body := ""
		if current.Payload != nil {
			body = fmt.Sprintf(genDeclCaseValue, gotype.GoType(current.Payload))
		}
		caseName := name + gotype.Exported(current.Name)
		fmt.Fprintf(&builder, genDeclCase, caseName, body, name)
	}
	return builder.String()
}

func genDeclLabelsOf(
	definition *model.Type,
	geometry string,
	first string,
	next string,
) string {
	name := gotype.TypeName(definition)
	var labels strings.Builder
	for index, label := range definition.Labels {
		constant := name + gotype.Exported(label)
		if index == 0 {
			fmt.Fprintf(&labels, first, constant, name)
			continue
		}
		fmt.Fprintf(&labels, next, constant)
	}
	return fmt.Sprintf(geometry, name, labels.String())
}

func genDeclResourceOf(definition *model.Type) string {
	var methods strings.Builder
	for _, method := range definition.Methods {
		if method.Kind != kind.Method {
			continue
		}
		member := callable.MethodOf(definition, method)
		fmt.Fprintf(&methods, DeclMethod, SignatureOf(member))
	}
	return fmt.Sprintf(genDeclResource, gotype.TypeName(definition), methods.String())
}

func SignatureOf(member callable.Func) string {
	params := []string{"ctx context.Context"}
	for _, param := range member.Func.Params {
		params = append(params, gotype.Local(param.Name)+" "+gotype.GoType(param.Type))
	}
	results := "error"
	if member.Func.Result != nil {
		results = fmt.Sprintf("(%s, error)", gotype.GoType(member.Func.Result))
	}
	return fmt.Sprintf("%s(%s) %s", member.Go, strings.Join(params, ", "), results)
}
