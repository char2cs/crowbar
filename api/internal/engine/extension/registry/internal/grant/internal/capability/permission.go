package capability

import "strings"

type Permission string

const (
	AgentsStart Permission = "agents:start"
	MCP         Permission = "mcp"
	Secret      Permission = "secret"
	FSRead      Permission = "fs:read"
	FSReadWrite Permission = "fs:read-write"

	processPrefix = "process:"
	netPrefix     = "net:"
	usePrefix     = "use:"
)

func Process(name string) Permission {
	return Permission(processPrefix + name)
}

func Net(host string) Permission {
	return Permission(netPrefix + host)
}

func Use(iface string) Permission {
	return Permission(usePrefix + iface)
}

func (c Permission) IsUse() bool {
	return strings.HasPrefix(string(c), usePrefix)
}

func (c Permission) IsNet() bool {
	return strings.HasPrefix(string(c), netPrefix)
}

func (c Permission) Host() string {
	return strings.TrimPrefix(string(c), netPrefix)
}

func (c Permission) Iface() string {
	return strings.TrimPrefix(string(c), usePrefix)
}
