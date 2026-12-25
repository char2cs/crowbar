package session

import (
	"context"
	"errors"
	"fmt"
	"net"
	"strings"

	"github.com/char2cs/crowbar/api/tests/extkit/session/client"
)

const (
	socketSuffix = ".sock"
	hooksSuffix  = ".hook"
)

func AwaitReleased(
	ctx context.Context,
	socket string,
) (
	err error,
) {
	conn, dialErr := (&net.Dialer{}).DialContext(ctx, client.UnixNetwork, socket)
	if dialErr != nil {
		return released(ctx, socket)
	}
	defer func() { err = errors.Join(err, conn.Close()) }()
	closed := make(chan struct{})
	go func() {
		defer close(closed)
		if _, err := conn.Read(make([]byte, 1)); err != nil {
			return
		}
	}()
	select {
	case <-closed:
		return nil
	case <-ctx.Done():
		return fmt.Errorf("await release of %s: %w", socket, ctx.Err())
	}
}

func released(
	ctx context.Context,
	socket string,
) error {
	if ctx.Err() != nil {
		return fmt.Errorf("await release of %s: %w", socket, ctx.Err())
	}
	return nil
}

func (s *Session) awaitPreviousReleased(
	ctx context.Context,
) (
	err error,
) {
	if s.engine == nil {
		return nil
	}
	hooks := s.client.Socket()
	for _, socket := range []string{hooks, strings.TrimSuffix(hooks, hooksSuffix) + socketSuffix} {
		err = errors.Join(err, AwaitReleased(ctx, socket))
	}
	return err
}
