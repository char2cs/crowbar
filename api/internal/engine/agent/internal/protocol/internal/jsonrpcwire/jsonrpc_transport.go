package jsonrpcwire

type JSONRPCTransport interface {
	Send([]byte) error
	Recv() ([]byte, error)
	Close() error
}
