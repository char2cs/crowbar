package extkit

import (
	"context"
	"errors"
	"fmt"
	"net"
	"strings"
)

const hooksSuffix = ".hooks"

func AwaitReleased(
	ctx context.Context,
	socket string,
) (
	err error,
) {
	conn, dialErr := (&net.Dialer{}).DialContext(ctx, unixNetwork, socket)
	if dialErr != nil {
		return released(ctx, socket)
	}
	defer func() { err = errors.Join(err, conn.Close()) }()
	closed := make(chan struct{})
	go func() {
		defer close(closed)
		_, _ = conn.Read(make([]byte, 1))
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

func (s *HarnessSession) awaitPreviousReleased(
	ctx context.Context,
) (
	err error,
) {
	if s.engine == nil {
		return nil
	}
	hooks := s.client.Socket()
	for _, socket := range []string{hooks, strings.TrimSuffix(hooks, hooksSuffix)} {
		err = errors.Join(err, AwaitReleased(ctx, socket))
	}
	return err
}
