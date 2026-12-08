package main

import "context"

type mcpTransport interface {
	exchange(ctx context.Context, id int, message rpcMessage) (rpcReply, error)
	notify(ctx context.Context, message rpcMessage) error
	close() error
}
