package mcp

type Request struct {
	Server       string
	Version      string
	Instructions string
	Body         []byte
}
