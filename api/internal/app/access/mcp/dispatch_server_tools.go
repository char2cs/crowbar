package mcp

import "github.com/char2cs/crowbar/api/internal/engine/mcp"

type dispatchServerTools struct {
	access  *Dispatch
	call    dispatchCall
	tools   []mcp.Tool
	refusal error
}
