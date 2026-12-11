package mcp

type DispatchRequest struct {
	Token     string
	Owner     string
	Server    string
	SessionID string
	Body      []byte
}
