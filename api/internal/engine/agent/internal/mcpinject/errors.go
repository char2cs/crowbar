package mcpinject

import "errors"

var (
	ErrUnauthorized = errors.New("mcpinject: token not accepted")
	ErrNotFound     = errors.New("mcpinject: server not injected for this token")
	ErrUnsupported  = errors.New("mcpinject: provider has no mcp injection")
)
