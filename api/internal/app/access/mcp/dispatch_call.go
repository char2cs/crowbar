package mcp

type dispatchCall struct {
	caller  DispatchVerified
	owner   string
	server  string
	session string
	rpcID   string
}
