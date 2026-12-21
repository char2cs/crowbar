package world

import (
	"fmt"
	"strings"

	"github.com/char2cs/crowbar/api/tools/witbind/internal/binding"
	"github.com/char2cs/crowbar/api/tools/witbind/internal/collect"
	"github.com/char2cs/crowbar/api/tools/witbind/internal/model"
	"github.com/char2cs/crowbar/api/tools/witbind/internal/typing"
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
	if !binding.HasImpl(iface) {
		return ""
	}
	return fmt.Sprintf(genWorldImplArg, typing.Exported(iface.Name))
}
