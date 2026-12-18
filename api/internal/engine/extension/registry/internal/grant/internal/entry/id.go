package entry

import (
	"strings"

	"github.com/char2cs/crowbar/api/internal/domain"
	"github.com/char2cs/crowbar/api/internal/engine/extension/registry/internal/grant/internal/capability"
)

const idSeparator = ":"

func (g Grant) ID() string {
	return g.Extension.String() + idSeparator + string(g.Capability)
}

func ParseID(id string) (
	extension domain.ExtensionID,
	granted capability.Capability,
	err error,
) {
	owner, rest, found := strings.Cut(id, idSeparator)
	if !found || rest == "" {
		return "", "", Unknown{ID: id}
	}
	extension, err = domain.NewExtensionID(owner)
	if err != nil {
		return "", "", Unknown{ID: id}
	}
	return extension, capability.Capability(rest), nil
}
