package conn

import (
	"context"
	"log/slog"
	"sync"

	"github.com/char2cs/crowbar/api/internal/core/safego"
	"github.com/char2cs/crowbar/api/internal/domain/event"
)

const (
	writeTask = "stream.write"
	closeTask = "stream.close"
)

const (
	CloseGoingAway       = 1001
	CloseUnsupportedData = 1003
)

type Connection interface {
	Push(f event.Frame) (accepted bool)
	PushLive(f event.Frame) (accepted bool)
	Purge(scope string)
	Await(ctx context.Context) (ready bool)
	BeginSnapshot(scope string)
	ClaimSnapshot(scope string) (claimed bool)
	EndSnapshot(scope string)
	Run()
	Close(code int, reason string)
	Wait()
}

type connection struct {
	socket Socket

	mu           sync.Mutex
	pending      []connOutgoing
	live         int
	ended        bool
	snapshotting map[string]bool

	wake  chan struct{}
	room  chan struct{}
	done  chan struct{}
	once  sync.Once
	tasks sync.WaitGroup
}

func New(
	socket Socket,
) Connection {
	return &connection{
		socket:       socket,
		snapshotting: map[string]bool{},
		wake:         make(chan struct{}, 1),
		room:         make(chan struct{}, 1),
		done:         make(chan struct{}),
	}
}

func (c *connection) Push(
	f event.Frame,
) (
	accepted bool,
) {
	return c.enqueue(connOutgoing{frame: f})
}

func (c *connection) PushLive(
	f event.Frame,
) (
	accepted bool,
) {
	return c.enqueue(connOutgoing{frame: f, live: true})
}

func (c *connection) enqueue(
	o connOutgoing,
) (
	accepted bool,
) {
	c.mu.Lock()
	if c.ended {
		c.mu.Unlock()
		return true
	}
	if c.refuses(o) {
		c.mu.Unlock()
		return false
	}
	c.pending = append(c.pending, o)
	if o.live {
		c.live++
	}
	c.mu.Unlock()
	signal(c.wake)
	return true
}

func (c *connection) refuses(
	o connOutgoing,
) (
	refused bool,
) {
	liveFull := o.live && c.live >= event.QueueSize
	hardFull := len(c.pending) >= event.HardQueueSize
	return liveFull || hardFull
}

func (c *connection) pop() (
	frame event.Frame,
	ok bool,
) {
	c.mu.Lock()
	defer c.mu.Unlock()
	if len(c.pending) == 0 {
		return event.Frame{}, false
	}
	next := c.pending[0]
	c.pending[0] = connOutgoing{}
	c.pending = c.pending[1:]
	if next.live {
		c.live--
	}
	if next.frame.T == event.FrameSynced {
		delete(c.snapshotting, next.frame.Scope)
	}
	signal(c.room)
	return next.frame, true
}

func (c *connection) Purge(
	scope string,
) {
	c.mu.Lock()
	kept := c.pending[:0]
	for _, o := range c.pending {
		if o.frame.Scope != scope {
			kept = append(kept, o)
			continue
		}
		if o.live {
			c.live--
		}
	}
	clear(c.pending[len(kept):])
	c.pending = kept
	delete(c.snapshotting, scope)
	c.mu.Unlock()
	signal(c.room)
}

func (c *connection) Await(
	ctx context.Context,
) (
	ready bool,
) {
	for {
		c.mu.Lock()
		ended, full := c.ended, len(c.pending) >= event.QueueSize
		c.mu.Unlock()
		if ended {
			return false
		}
		if !full {
			return true
		}
		select {
		case <-c.room:
		case <-c.done:
			return false
		case <-ctx.Done():
			return false
		}
	}
}

func (c *connection) BeginSnapshot(
	scope string,
) {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.snapshotting[scope] = true
}

func (c *connection) ClaimSnapshot(
	scope string,
) (
	claimed bool,
) {
	c.mu.Lock()
	defer c.mu.Unlock()
	if c.snapshotting[scope] {
		return false
	}
	c.snapshotting[scope] = true
	return true
}

func (c *connection) EndSnapshot(
	scope string,
) {
	c.mu.Lock()
	defer c.mu.Unlock()
	delete(c.snapshotting, scope)
}

func (c *connection) Run() {
	c.tasks.Add(1)
	go func() {
		defer c.tasks.Done()
		defer safego.Recover(writeTask)
		c.write()
	}()
}

func (c *connection) write() {
	for {
		select {
		case <-c.done:
			return
		case <-c.wake:
		}
		if !c.drain() {
			return
		}
	}
}

func (c *connection) drain() (
	delivered bool,
) {
	for f, ok := c.pop(); ok; f, ok = c.pop() {
		if err := c.socket.WriteJSON(f); err != nil {
			c.Close(CloseGoingAway, "write failed")
			return false
		}
	}
	return true
}

func (c *connection) Close(
	code int,
	reason string,
) {
	c.once.Do(func() { c.end(code, reason) })
}

func (c *connection) end(
	code int,
	reason string,
) {
	c.mu.Lock()
	c.ended = true
	c.pending = nil
	c.mu.Unlock()
	close(c.done)
	c.tasks.Add(1)
	go c.closeSocket(code, reason)
}

func (c *connection) closeSocket(
	code int,
	reason string,
) {
	defer c.tasks.Done()
	defer safego.Recover(closeTask)
	if err := c.socket.CloseWith(code, reason); err != nil {
		slog.Debug("stream: close a connection", "code", code, "err", err)
	}
}

func (c *connection) Wait() {
	c.tasks.Wait()
}

func signal(
	ch chan<- struct{},
) {
	select {
	case ch <- struct{}{}:
	default:
	}
}
