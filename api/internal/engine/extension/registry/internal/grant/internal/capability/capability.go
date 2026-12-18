package capability

import "strings"

type Capability string

const (
	AgentsStart Capability = "agents:start"
	MCP         Capability = "mcp"
	Secret      Capability = "secret"
	FSRead      Capability = "fs:read"
	FSReadWrite Capability = "fs:read-write"

	processPrefix = "process:"
	netPrefix     = "net:"
	usePrefix     = "use:"
)

func Process(name string) Capability {
	return Capability(processPrefix + name)
}

func Net(host string) Capability {
	return Capability(netPrefix + host)
}

func Use(iface string) Capability {
	return Capability(usePrefix + iface)
}

func (c Capability) IsUse() bool {
	return strings.HasPrefix(string(c), usePrefix)
}

func (c Capability) IsNet() bool {
	return strings.HasPrefix(string(c), netPrefix)
}

func (c Capability) Host() string {
	return strings.TrimPrefix(string(c), netPrefix)
}

func (c Capability) Iface() string {
	return strings.TrimPrefix(string(c), usePrefix)
}
