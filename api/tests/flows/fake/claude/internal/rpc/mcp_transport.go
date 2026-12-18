package rpc

import "context"

type McpTransport interface {
	Exchange(ctx context.Context, id int, message RpcMessage) (RpcReply, error)
	Notify(ctx context.Context, message RpcMessage) error
	Close() error
}
