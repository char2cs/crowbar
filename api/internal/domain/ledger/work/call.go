package work

import (
	"strings"

	"github.com/char2cs/crowbar/api/internal/domain/ledger/row"
	"github.com/char2cs/crowbar/api/internal/domain/ledger/tool"
)

const (
	planKind     = "plan"
	failedStatus = "error"
	serverStart  = "mcp__"
	serverEnd    = "__"
	editorServer = "editor_"
	coreServer   = "crw"
	namedServer  = "crowbar"
)

type call struct {
	ToolID         string `json:"toolId"`
	Phase          string `json:"phase"`
	Name           string `json:"name"`
	Kind           string `json:"kind"`
	Status         string `json:"status"`
	MCPServer      string `json:"mcpServer"`
	AddressesScope string `json:"addressesScope"`
}

func (c call) hidden() bool {
	if c.AddressesScope != "" || c.ownServer() {
		return true
	}
	return c.Kind == tool.KindMeta || c.Kind == planKind
}

func (c call) ownServer() bool {
	server := c.MCPServer
	if named, ok := strings.CutPrefix(c.Name, serverStart); ok && server == "" {
		server, _, _ = strings.Cut(named, serverEnd)
	}
	first, _, _ := strings.Cut(strings.TrimPrefix(server, editorServer), "_")
	return first == coreServer || server == namedServer
}

func (c call) standsAlone() bool {
	return c.Phase == tool.Fail || c.Status == failedStatus || c.Kind == tool.KindSubagent
}

func callOf(
	r row.Row,
) (
	called call,
	ok bool,
) {
	if r.Kind != row.KindToolCall && r.Kind != row.KindAsk {
		return call{}, false
	}
	called, err := row.DecodeBody[call](r)
	return called, err == nil
}
