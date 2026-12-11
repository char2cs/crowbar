package mcp

type DispatchResponse struct {
	Body      []byte
	SessionID string
	Send      bool
}
