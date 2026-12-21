package grant

import (
	domainextension "github.com/char2cs/crowbar/api/internal/domain/extension"
	"github.com/char2cs/crowbar/api/internal/engine/extension/registry/internal/grant/internal/ask"
	"github.com/char2cs/crowbar/api/internal/engine/extension/registry/internal/grant/internal/entry"
)

func Process(
	name string,
) Capability {
	return ask.Process(name)
}

func Net(
	host string,
) Capability {
	return ask.Net(host)
}

func Use(
	iface string,
) Capability {
	return ask.Use(iface)
}

func ParseID(
	id string,
) (
	extension domainextension.ID,
	granted Capability,
	err error,
) {
	return entry.ParseID(id)
}

func Diff(
	previous Ask,
	next Ask,
) Change {
	return ask.Diff(previous, next)
}
