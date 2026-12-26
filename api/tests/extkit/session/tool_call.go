package session

type ToolCall struct {
	Relay     string
	Server    string
	Token     string
	Name      string
	Arguments any
}
