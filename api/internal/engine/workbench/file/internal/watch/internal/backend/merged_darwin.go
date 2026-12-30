//go:build darwin && cgo

package backend

import (
	"errors"
	"sync"

	"github.com/char2cs/crowbar/api/internal/core/safego"
	"github.com/char2cs/crowbar/api/internal/engine/workbench/file/internal/watch/internal/stream"
)

type merged struct {
	tree   stream.Backend
	names  stream.Backend
	out    chan stream.Event
	done   chan struct{}
	exited chan struct{}
	close  func() error
}

func merge(
	tree stream.Backend,
	names stream.Backend,
) (
	be stream.Backend,
) {
	m := &merged{
		tree:   tree,
		names:  names,
		out:    make(chan stream.Event),
		done:   make(chan struct{}),
		exited: make(chan struct{}),
	}
	m.close = sync.OnceValue(m.shut)
	go m.relay()
	be = m
	return be
}

func (m *merged) Events() <-chan stream.Event {
	return m.out
}

func (m *merged) Errors() <-chan error {
	return m.tree.Errors()
}

func (m *merged) Drain() {
	if draining, ok := m.tree.(interface{ Drain() }); ok {
		draining.Drain()
	}
}

func (m *merged) Close() error {
	return m.close()
}

func (m *merged) shut() error {
	close(m.done)
	err := errors.Join(m.tree.Close(), m.names.Close())
	<-m.exited
	return err
}

func (m *merged) relay() {
	defer close(m.exited)
	defer close(m.out)
	defer safego.Recover("workbench.file.watch.merged")
	for m.step() {
		continue
	}
}

func (m *merged) step() bool {
	select {
	case event, open := <-m.tree.Events():
		return open && m.send(event)
	case event, open := <-m.names.Events():
		return open && m.send(event)
	case <-m.done:
		return false
	}
}

func (m *merged) send(
	event stream.Event,
) bool {
	select {
	case m.out <- event:
		return true
	case <-m.done:
		return false
	}
}
