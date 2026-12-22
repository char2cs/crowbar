package mcpview

type Request struct {
	Token     string
	Owner     string
	Server    string
	SessionID string
	Body      []byte
}
