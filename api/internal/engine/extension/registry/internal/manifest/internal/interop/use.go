package interop

import (
	"strings"

	"github.com/char2cs/crowbar/api/internal/engine/extension/registry/internal/manifest/internal/check"
	"github.com/char2cs/crowbar/api/internal/engine/extension/registry/internal/manifest/internal/identity"
	"github.com/char2cs/crowbar/api/internal/engine/extension/registry/internal/manifest/internal/refuse"
	"github.com/char2cs/crowbar/api/internal/engine/extension/registry/internal/manifest/internal/world"
)

type Use struct {
	Iface string `yaml:"iface"`
}

func isInterfaceRef(reference string) bool {
	name, text, found := strings.Cut(reference, world.Separator)
	if !found {
		return false
	}
	if _, valid := world.ParseVersion(text); !valid {
		return false
	}
	namespace, rest, found := strings.Cut(name, namespaceSeparator)
	if !found {
		return false
	}
	pkg, iface, found := strings.Cut(rest, interfaceSeparator)
	return found && check.IsIdentifier(namespace, identity.IDJoiner) && check.IsIdentifier(pkg, identity.IDJoiner) && check.IsIdentifier(iface, identity.IDJoiner)
}

func checkUses(uses []Use) error {
	used := make([]string, 0, len(uses))
	for index, use := range uses {
		if !isInterfaceRef(use.Iface) {
			return refuse.Rejectf(refuse.Indexed(refuse.KeyUses, index, "iface"), reasonInterface, use.Iface)
		}
		used = append(used, use.Iface)
	}
	return refuse.Duplicate(refuse.KeyUses, used)
}
