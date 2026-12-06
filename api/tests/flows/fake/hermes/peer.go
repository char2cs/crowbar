package hermesfake

import "context"

type Peer interface {
	Send(line []byte) error
	Receive(ctx context.Context) ([]byte, error)
	Close() error
}
