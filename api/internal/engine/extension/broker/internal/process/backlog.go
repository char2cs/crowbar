package process

import "sync"

const pieceSize = 64 << 10

type backlog struct {
	mu   sync.Mutex
	held []byte
	most int
	room chan struct{}
}

func newBacklog(
	most int,
) *backlog {
	return &backlog{most: max(most, readSize), room: make(chan struct{}, 1)}
}

func (b *backlog) add(
	data []byte,
) (
	rest []byte,
) {
	b.mu.Lock()
	defer b.mu.Unlock()
	fits := min(len(data), b.most-len(b.held))
	b.held = append(b.held, data[:fits]...)
	return data[fits:]
}

func (b *backlog) take() (piece []byte) {
	b.mu.Lock()
	defer b.mu.Unlock()
	size := min(len(b.held), pieceSize)
	piece, b.held = b.held[:size:size], b.held[size:]
	if len(b.held) == 0 {
		b.held = nil
	}
	signal(b.room)
	return piece
}

func signal(
	to chan struct{},
) {
	select {
	case to <- struct{}{}:
	default:
	}
}
