package contribution

import (
	"strings"

	"github.com/char2cs/crowbar/api/internal/engine/extension/registry/internal/grant"
	"github.com/char2cs/crowbar/api/internal/engine/extension/registry/internal/manifest"
)

const versionSeparator = "@"

func provided(
	ref string,
) Interface {
	return Interface{Ref: ref}
}

func used(
	declared manifest.Use,
) string {
	return declared.Iface
}

func useCapability(
	declared manifest.Use,
) grant.Capability {
	name, _, _ := strings.Cut(declared.Iface, versionSeparator)
	return grant.Use(name)
}
