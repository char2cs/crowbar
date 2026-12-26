package jsonrpcwire

type Transport interface {
	Send([]byte) error
	Recv() ([]byte, error)
	Close() error
}
