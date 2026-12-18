package jsonrpcconn

import (
	"sync"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/protocol/internal/jsonrpcwire"
)

const jsonrpcMaxQueued = 8192

type jsonrpcMailbox struct {
	mu        sync.Mutex
	queue     []jsonrpcwire.JSONRPCFrame
	finished  bool
	abandoned bool
	overflow  bool

	wake chan struct{}
	out  chan jsonrpcwire.JSONRPCFrame
	stop chan struct{}
	once sync.Once
}

func newJSONRPCMailbox() *jsonrpcMailbox {
	return &jsonrpcMailbox{
		wake: make(chan struct{}, 1),
		out:  make(chan jsonrpcwire.JSONRPCFrame),
		stop: make(chan struct{}),
	}
}

func (m *jsonrpcMailbox) push(frame jsonrpcwire.JSONRPCFrame) bool {
	m.mu.Lock()
	if len(m.queue) >= jsonrpcMaxQueued {
		m.overflow = true
		m.mu.Unlock()
		m.abandon()
		return false
	}
	m.queue = append(m.queue, frame)
	m.mu.Unlock()
	m.signal()
	return true
}

func (m *jsonrpcMailbox) finish() {
	m.mu.Lock()
	m.finished = true
	m.mu.Unlock()
	m.signal()
}

func (m *jsonrpcMailbox) abandon() {
	m.mu.Lock()
	m.abandoned = true
	m.queue = nil
	m.mu.Unlock()
	m.once.Do(func() { close(m.stop) })
}

func (m *jsonrpcMailbox) overflowed() bool {
	m.mu.Lock()
	defer m.mu.Unlock()
	return m.overflow
}

func (m *jsonrpcMailbox) signal() {
	select {
	case m.wake <- struct{}{}:
	default:
	}
}

func (m *jsonrpcMailbox) deliver() {
	defer close(m.out)
	for {
		frame, ok, done := m.next()
		if done {
			return
		}
		if !ok {
			m.park()
			continue
		}
		if !m.emit(frame) {
			return
		}
	}
}

func (m *jsonrpcMailbox) park() {
	select {
	case <-m.wake:
	case <-m.stop:
	}
}

func (m *jsonrpcMailbox) emit(frame jsonrpcwire.JSONRPCFrame) bool {
	select {
	case m.out <- frame:
		return true
	case <-m.stop:
		return false
	}
}

func (m *jsonrpcMailbox) next() (
	frame jsonrpcwire.JSONRPCFrame,
	ok bool,
	done bool,
) {
	m.mu.Lock()
	defer m.mu.Unlock()
	if m.abandoned {
		return jsonrpcwire.JSONRPCFrame{}, false, true
	}
	if len(m.queue) == 0 {
		return jsonrpcwire.JSONRPCFrame{}, false, m.finished
	}
	frame = m.queue[0]
	m.queue[0] = jsonrpcwire.JSONRPCFrame{}
	m.queue = m.queue[1:]
	if len(m.queue) == 0 {
		m.queue = nil
	}
	return frame, true, false
}
