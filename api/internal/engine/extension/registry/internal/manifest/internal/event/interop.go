package event

import (
	"strings"

	"github.com/char2cs/crowbar/api/internal/engine/extension/registry/internal/manifest/internal/charset"
	"github.com/char2cs/crowbar/api/internal/engine/extension/registry/internal/manifest/internal/document"
	"github.com/char2cs/crowbar/api/internal/engine/extension/registry/internal/manifest/internal/file"
	"github.com/char2cs/crowbar/api/internal/engine/extension/registry/internal/manifest/internal/identity"
	"github.com/char2cs/crowbar/api/internal/engine/extension/registry/internal/manifest/internal/refuse"
	"github.com/char2cs/crowbar/api/internal/engine/extension/registry/internal/manifest/internal/world"
)

const (
	namespaceSeparator = ":"
	interfaceSeparator = "/"
	interfacesDir      = "interfaces/"
	interfaceSuffix    = ".json"
	reasonInterface    = "%q must be <namespace>:<package>/<interface>@<major>.<minor>.<patch>"
)

func CheckInterop(parsed document.Manifest) error {
	for _, provided := range parsed.Provides {
		if !isInterfaceRef(provided) {
			return refuse.Rejectf(refuse.KeyProvides, reasonInterface, provided)
		}
	}
	if err := refuse.Duplicate(refuse.KeyProvides, parsed.Provides); err != nil {
		return err
	}
	if err := requireInterfaceFiles(parsed); err != nil {
		return err
	}
	used := make([]string, 0, len(parsed.Uses))
	for index, use := range parsed.Uses {
		if !isInterfaceRef(use.Iface) {
			return refuse.Rejectf(refuse.Indexed(refuse.KeyUses, index, "iface"), reasonInterface, use.Iface)
		}
		used = append(used, use.Iface)
	}
	return refuse.Duplicate(refuse.KeyUses, used)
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
	return found && charset.IsIdentifier(namespace, identity.IDJoiner) && charset.IsIdentifier(pkg, identity.IDJoiner) && charset.IsIdentifier(iface, identity.IDJoiner)
}

func requireInterfaceFiles(parsed document.Manifest) error {
	for _, provided := range parsed.Provides {
		if err := file.RequireFile(parsed, refuse.KeyProvides, InterfaceFile(provided)); err != nil {
			return err
		}
	}
	return nil
}

func InterfaceFile(
	reference string,
) string {
	name, _, _ := strings.Cut(reference, world.Separator)
	_, iface, _ := strings.Cut(name, interfaceSeparator)
	return interfacesDir + iface + interfaceSuffix
}
