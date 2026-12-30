package hooklistener

import (
	"context"
	"errors"
	"fmt"
	"net"
	"net/http"
	"time"
)

const (
	loopbackAddress   = "127.0.0.1:0"
	urlScheme         = "http://"
	readHeaderTimeout = 30 * time.Second
)

type Listener struct {
	listener net.Listener
	server   *http.Server
	release  context.CancelFunc
}

func Listen(
	ctx context.Context,
	next http.Handler,
	publisher Publisher,
) (
	listener *Listener,
	err error,
) {
	var config net.ListenConfig
	bound, err := config.Listen(ctx, "tcp", loopbackAddress)
	if err != nil {
		return nil, fmt.Errorf("hooklistener: listen: %w", err)
	}
	requests, release := context.WithCancel(context.WithoutCancel(ctx))
	server := &http.Server{
		Handler:           Gate(next),
		ReadHeaderTimeout: readHeaderTimeout,
		BaseContext:       func(net.Listener) context.Context { return requests },
	}
	listener = &Listener{listener: bound, server: server, release: release}
	if err = publisher.Publish(listener.URL()); err != nil {
		return nil, errors.Join(fmt.Errorf("hooklistener: publish: %w", err), listener.Close())
	}
	return listener, nil
}

func (l *Listener) Addr() net.Addr {
	return l.listener.Addr()
}

func (l *Listener) URL() string {
	return urlScheme + l.listener.Addr().String()
}

func (l *Listener) Serve() error {
	return l.server.Serve(l.listener)
}

func (l *Listener) Shutdown(
	ctx context.Context,
) error {
	err := l.server.Shutdown(ctx)
	switch {
	case err == nil:
		return nil
	case errors.Is(err, context.DeadlineExceeded):
		l.release()
		if closeErr := l.server.Close(); closeErr != nil && !errors.Is(closeErr, net.ErrClosed) {
			return fmt.Errorf("hooklistener: close after deadline: %w", closeErr)
		}
		return nil
	default:
		return errors.Join(err, l.Close())
	}
}

func (l *Listener) Close() (err error) {
	l.release()
	err = l.server.Close()
	if closeErr := l.listener.Close(); closeErr != nil && !errors.Is(closeErr, net.ErrClosed) {
		err = errors.Join(err, fmt.Errorf("hooklistener: close listener: %w", closeErr))
	}
	return err
}
