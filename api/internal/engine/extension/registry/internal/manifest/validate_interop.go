package manifest

import (
	"strings"
)

const (
	namespaceSeparator = ":"
	interfaceSeparator = "/"
	interfacesDir      = "interfaces/"
	interfaceSuffix    = ".json"
	reasonInterface    = "%q must be <namespace>:<package>/<interface>@<major>.<minor>.<patch>"
)

func validateInterop(parsed Manifest) error {
	for _, provided := range parsed.Provides {
		if !isInterfaceRef(provided) {
			return rejectf(keyProvides, reasonInterface, provided)
		}
	}
	if err := rejectDuplicate(keyProvides, parsed.Provides); err != nil {
		return err
	}
	if err := requireInterfaceFiles(parsed); err != nil {
		return err
	}
	used := make([]string, 0, len(parsed.Uses))
	for index, use := range parsed.Uses {
		if !isInterfaceRef(use.Iface) {
			return rejectf(indexed(keyUses, index, "iface"), reasonInterface, use.Iface)
		}
		used = append(used, use.Iface)
	}
	return rejectDuplicate(keyUses, used)
}

func isInterfaceRef(reference string) bool {
	name, text, found := strings.Cut(reference, worldSeparator)
	if !found {
		return false
	}
	if _, valid := parseVersion(text); !valid {
		return false
	}
	namespace, rest, found := strings.Cut(name, namespaceSeparator)
	if !found {
		return false
	}
	pkg, iface, found := strings.Cut(rest, interfaceSeparator)
	return found && isIdentifier(namespace, idJoiner) && isIdentifier(pkg, idJoiner) && isIdentifier(iface, idJoiner)
}

func requireInterfaceFiles(parsed Manifest) error {
	for _, provided := range parsed.Provides {
		if err := requireFile(parsed, keyProvides, InterfaceFile(provided)); err != nil {
			return err
		}
	}
	return nil
}

func InterfaceFile(
	reference string,
) string {
	name, _, _ := strings.Cut(reference, worldSeparator)
	_, iface, _ := strings.Cut(name, interfaceSeparator)
	return interfacesDir + iface + interfaceSuffix
}
