package jsonrpcconn

import (
	"bufio"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/apiwire"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/connectref"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/jsonrpcwire"
)

func New(stdio connectref.Stdio) *apiwire.Wire {
	return NewTransport(&jsonrpcStdioTransport{
		Stdio: stdio,
		lines: bufio.NewReader(stdio.Out),
	})
}

func NewTransport(transport jsonrpcwire.Transport) *apiwire.Wire {
	link := &conn{
		transport: transport,
		pending:   make(map[int64]chan jsonrpcwire.Envelope),
		mailbox:   newJSONRPCMailbox(),
		closed:    make(chan struct{}),
	}
	go link.readLoop()
	go link.mailbox.deliver()
	return apiwire.NewWire(link, link, link, link)
}
