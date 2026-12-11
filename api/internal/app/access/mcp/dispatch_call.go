package mcp

import "github.com/char2cs/crowbar/api/internal/engine/agent"

type dispatchCall struct {
	caller  agent.Caller
	owner   string
	server  string
	session string
	rpcID   string
}
