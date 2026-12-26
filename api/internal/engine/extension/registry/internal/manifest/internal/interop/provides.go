package interop

import (
	"strings"

	"github.com/char2cs/crowbar/api/internal/engine/extension/registry/internal/manifest/internal/check"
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

func Check(
	provides []string,
	uses []Use,
	listing check.Listing,
) error {
	for _, provided := range provides {
		if !isInterfaceRef(provided) {
			return refuse.Rejectf(refuse.KeyProvides, reasonInterface, provided)
		}
	}
	if err := refuse.Duplicate(refuse.KeyProvides, provides); err != nil {
		return err
	}
	if err := requireInterfaceFiles(provides, listing); err != nil {
		return err
	}
	return checkUses(uses)
}

func requireInterfaceFiles(
	provides []string,
	listing check.Listing,
) error {
	for _, provided := range provides {
		if err := check.RequireFile(listing, refuse.KeyProvides, InterfaceFile(provided)); err != nil {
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
