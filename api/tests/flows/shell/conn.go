package shell

import (
	"bufio"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net"
	"sync"
	"time"
)

const (
	dialNetwork = "unix"
	opReady     = "ready"
	fieldID     = "id"
	fieldOp     = "op"
	lineEnd     = '\n'
)

var ErrMismatchedReply = errors.New("shell: driver answered a different request")

type Conn struct {
	mu     sync.Mutex
	socket net.Conn
	reader *bufio.Reader
	nextID uint64
}

func Dial(
	ctx context.Context,
	path string,
	poll time.Duration,
) (
	conn *Conn,
	err error,
) {
	ticker := time.NewTicker(poll)
	defer ticker.Stop()
	var dialer net.Dialer
	for {
		socket, dialErr := dialer.DialContext(ctx, dialNetwork, path)
		if dialErr == nil {
			return awaitReady(ctx, &Conn{socket: socket, reader: bufio.NewReader(socket)})
		}
		select {
		case <-ctx.Done():
			return nil, errors.Join(fmt.Errorf("dial driver %s: %w", path, context.Cause(ctx)), dialErr)
		case <-ticker.C:
		}
	}
}

func awaitReady(
	ctx context.Context,
	conn *Conn,
) (
	*Conn,
	error,
) {
	if _, err := conn.Call(ctx, opReady, nil); err != nil {
		return nil, errors.Join(fmt.Errorf("await driver ready: %w", err), conn.Close())
	}
	return conn, nil
}

func (c *Conn) Call(
	ctx context.Context,
	op string,
	fields map[string]any,
) (
	reply Reply,
	err error,
) {
	c.mu.Lock()
	defer c.mu.Unlock()
	fired := make(chan struct{})
	var interrupted error
	stop := context.AfterFunc(ctx, func() {
		defer close(fired)
		interrupted = c.socket.SetDeadline(time.Now())
	})
	defer func() {
		if !stop() {
			<-fired
			err = errors.Join(err, context.Cause(ctx), interrupted, c.socket.SetDeadline(time.Time{}))
		}
	}()
	c.nextID++
	return c.exchange(c.nextID, op, fields)
}

func (c *Conn) exchange(
	id uint64,
	op string,
	fields map[string]any,
) (
	reply Reply,
	err error,
) {
	if err = c.send(id, op, fields); err != nil {
		return Reply{}, fmt.Errorf("call %s: %w", op, err)
	}
	if reply, err = c.receive(); err != nil {
		return Reply{}, fmt.Errorf("call %s: %w", op, err)
	}
	if reply.ID != id {
		return Reply{}, fmt.Errorf("call %s: id %d, want %d: %w", op, reply.ID, id, ErrMismatchedReply)
	}
	if reply.Status == statusError {
		return Reply{}, &RefusedError{Op: op, Message: reply.Message}
	}
	return reply, nil
}

func (c *Conn) send(
	id uint64,
	op string,
	fields map[string]any,
) error {
	body := map[string]any{fieldID: id, fieldOp: op}
	for key, value := range fields {
		body[key] = value
	}
	line, err := json.Marshal(body)
	if err != nil {
		return fmt.Errorf("encode: %w", err)
	}
	if _, err = c.socket.Write(append(line, lineEnd)); err != nil {
		return fmt.Errorf("write: %w", err)
	}
	return nil
}

func (c *Conn) receive() (
	reply Reply,
	err error,
) {
	line, err := c.reader.ReadBytes(lineEnd)
	if err != nil {
		return Reply{}, fmt.Errorf("read: %w", err)
	}
	if err = json.Unmarshal(line, &reply); err != nil {
		return Reply{}, fmt.Errorf("decode: %w", err)
	}
	return reply, nil
}

func (c *Conn) Close() error {
	return c.socket.Close()
}
