package entry

import (
	"strings"

	domainextension "github.com/char2cs/crowbar/api/internal/domain/extension"
	"github.com/char2cs/crowbar/api/internal/engine/extension/registry/internal/grant/internal/capability"
)

const idSeparator = ":"

func (g Grant) ID() string {
	return g.Extension.String() + idSeparator + string(g.Capability)
}

func ParseID(id string) (
	extension domainextension.ID,
	granted capability.Permission,
	err error,
) {
	owner, rest, found := strings.Cut(id, idSeparator)
	if !found || rest == "" {
		return "", "", Unknown{ID: id}
	}
	extension, err = domainextension.NewID(owner)
	if err != nil {
		return "", "", Unknown{ID: id}
	}
	return extension, capability.Permission(rest), nil
}
