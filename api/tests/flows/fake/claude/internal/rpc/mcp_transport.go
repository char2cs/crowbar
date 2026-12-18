package rpc

import "context"

type McpTransport interface {
	Exchange(ctx context.Context, id int, message Message) (Reply, error)
	Notify(ctx context.Context, message Message) error
	Close() error
}
