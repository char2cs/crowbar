package mcp

type Request struct {
	Server       string
	Instructions string
	Body         []byte
}
