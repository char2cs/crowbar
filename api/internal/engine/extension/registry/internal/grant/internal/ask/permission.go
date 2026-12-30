package ask

import (
	"strings"

	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/fetch"
)

type Permission string

const (
	AgentsStart      Permission = "agents:start"
	AgentsBackground Permission = "agents:background"
	ThreadsRead      Permission = "threads:read"
	WebReturn        Permission = "web-return"
	Instructions     Permission = "instructions"
	MCP              Permission = "mcp"
	Secret           Permission = "secret"
	FSRead           Permission = "fs:read"
	FSReadWrite      Permission = "fs:read-write"
	ProcessAny       Permission = processPrefix + anyName
	NetAny           Permission = netPrefix + fetch.AnyHost
	UseAny           Permission = usePrefix + anyName

	processPrefix = "process:"
	netPrefix     = "net:"
	usePrefix     = "use:"
	anyName       = "*"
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

func (c Permission) NamesInterface() bool {
	return c != UseAny && strings.HasPrefix(string(c), usePrefix)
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
