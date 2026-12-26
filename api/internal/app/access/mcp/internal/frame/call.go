package frame

import "github.com/char2cs/crowbar/api/internal/app/access/mcp/internal/caller"

type Call struct {
	Caller  caller.Verified
	Owner   string
	Server  string
	Session string
	RPCID   string
}
