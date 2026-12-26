package world

import (
	"fmt"
	"strings"

	"github.com/char2cs/crowbar/api/tools/witbind/internal/gen/collect"
	"github.com/char2cs/crowbar/api/tools/witbind/internal/gen/host"
	"github.com/char2cs/crowbar/api/tools/witbind/internal/gen/typing"
	"github.com/char2cs/crowbar/api/tools/witbind/internal/wit/model"
)

func Emit(
	scope *collect.Scope,
	impls []*model.Interface,
) string {
	var imports, bindings, creates, closes, links strings.Builder
	for _, iface := range impls {
		fmt.Fprintf(&imports, genWorldImportField, typing.Exported(iface.Name), typing.GoPackage(iface.Name)+".Host")
	}
	for _, iface := range scope.Imports {
		name := typing.GoPackage(iface.Name)
		field := typing.Local(iface.Name)
		fmt.Fprintf(&bindings, genWorldBindingField, field, name)
		fmt.Fprintf(&creates, genWorldCreate, field, name)
		fmt.Fprintf(&closes, genWorldClose, field)
		fmt.Fprintf(&links, genWorldLink, field, name, genWorldImplArgOf(iface))
	}
	return fmt.Sprintf(genWorldHead, imports.String(), bindings.String(), creates.String(), closes.String(), links.String())
}

func genWorldImplArgOf(iface *model.Interface) string {
	if !host.HasImpl(iface) {
		return ""
	}
	return fmt.Sprintf(genWorldImplArg, typing.Exported(iface.Name))
}
