package registry

import "github.com/char2cs/crowbar/api/internal/engine/extension/registry/internal/grant"

type Capability = grant.Capability

func ProcessCapability(
	name string,
) Capability {
	return grant.Process(name)
}

func NetCapability(
	host string,
) Capability {
	return grant.Net(host)
}

func UseCapability(
	iface string,
) Capability {
	return grant.Use(iface)
}
