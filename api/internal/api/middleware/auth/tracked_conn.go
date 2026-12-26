package auth

import (
	"fmt"
	"net"
	"sync"
)

type trackedConn struct {
	net.Conn
	owner     *Conns
	clientID  string
	closeOnce sync.Once
}

func (c *trackedConn) Close() error {
	c.closeOnce.Do(func() { c.owner.untrack(c) })
	if err := c.Conn.Close(); err != nil {
		return fmt.Errorf("auth: close client conn: %w", err)
	}
	return nil
}
