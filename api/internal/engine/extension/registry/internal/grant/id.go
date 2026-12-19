package grant

import (
	"strings"

	"github.com/char2cs/crowbar/api/internal/domain/extension"
)

const idSeparator = ":"

func (g Grant) ID() string {
	return g.Extension.String() + idSeparator + string(g.Capability)
}

func ParseID(id string) (
	parsed extension.ID,
	capability Capability,
	err error,
) {
	raw, rest, found := strings.Cut(id, idSeparator)
	if !found || rest == "" {
		return "", "", Unknown{ID: id}
	}
	parsed, err = extension.NewID(raw)
	if err != nil {
		return "", "", Unknown{ID: id}
	}
	return parsed, Capability(rest), nil
}
