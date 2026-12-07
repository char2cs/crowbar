package fault

import (
	"context"
	"errors"
	"fmt"
	"io"
	"net"
	"strings"
	"sync"
	"syscall"
	"time"
)

const (
	tcpNetwork   = "tcp"
	unixScheme   = "unix://"
	httpScheme   = "http://"
	listenAddr   = "127.0.0.1:0"
	dialTimeout  = 5 * time.Second
	loopCount    = 2
	pipesPerLink = 2
)

type Proxy struct {
	listener net.Listener
	target   string
	incoming chan net.Conn
	cuts     chan chan struct{}
	restores chan chan struct{}
	finished chan error
	done     chan struct{}
	result   chan error
	workers  sync.WaitGroup
}

func StartProxy(
	ctx context.Context,
	target string,
) (
	proxy *Proxy,
	err error,
) {
	var config net.ListenConfig
	listener, err := config.Listen(ctx, tcpNetwork, listenAddr)
	if err != nil {
		return nil, fmt.Errorf("start proxy: %w", err)
	}
	proxy = &Proxy{
		listener: listener,
		target:   target,
		incoming: make(chan net.Conn),
		cuts:     make(chan chan struct{}),
		restores: make(chan chan struct{}),
		finished: make(chan error),
		done:     make(chan struct{}),
		result:   make(chan error, 1),
	}
	proxy.workers.Add(loopCount)
	go proxy.accept()
	go proxy.own(ctx)
	return proxy, nil
}

func (p *Proxy) Address() string {
	return p.listener.Addr().String()
}

func (p *Proxy) Cut(
	ctx context.Context,
) error {
	return p.command(ctx, p.cuts)
}

func (p *Proxy) Restore(
	ctx context.Context,
) error {
	return p.command(ctx, p.restores)
}

func (p *Proxy) Inject(
	ctx context.Context,
	_ string,
) error {
	return p.Cut(ctx)
}

func (p *Proxy) Close() error {
	close(p.done)
	listenErr := p.listener.Close()
	p.workers.Wait()
	return errors.Join(listenErr, <-p.result)
}

func (p *Proxy) command(
	ctx context.Context,
	commands chan chan struct{},
) error {
	ack := make(chan struct{})
	select {
	case commands <- ack:
	case <-ctx.Done():
		return fmt.Errorf("proxy command: %w", ctx.Err())
	}
	select {
	case <-ack:
		return nil
	case <-ctx.Done():
		return fmt.Errorf("proxy command: %w", ctx.Err())
	}
}

func (p *Proxy) accept() {
	defer p.workers.Done()
	defer close(p.incoming)
	for {
		conn, err := p.listener.Accept()
		if err != nil {
			return
		}
		p.incoming <- conn
	}
}

func (p *Proxy) own(
	ctx context.Context,
) {
	defer p.workers.Done()
	var open []net.Conn
	var failures []error
	state := linkUp
	for {
		select {
		case conn := <-p.incoming:
			open, failures = p.receive(ctx, conn, open, failures, state)
		case ack := <-p.cuts:
			failures = append(failures, closeAll(open))
			open, state = nil, linkCut
			close(ack)
		case ack := <-p.restores:
			state = linkUp
			close(ack)
		case err := <-p.finished:
			failures = append(failures, err)
		case <-p.done:
			failures = append(failures, closeAll(open), drain(p.incoming))
			p.result <- errors.Join(failures...)
			return
		}
	}
}

func (p *Proxy) receive(
	ctx context.Context,
	client net.Conn,
	open []net.Conn,
	failures []error,
	state link,
) (
	admitted []net.Conn,
	failed []error,
) {
	if state == linkCut {
		return open, append(failures, closeConn(client))
	}
	admitted, err := p.admit(ctx, client, open)
	return admitted, append(failures, err)
}

func (p *Proxy) admit(
	ctx context.Context,
	client net.Conn,
	open []net.Conn,
) (
	admitted []net.Conn,
	err error,
) {
	dialCtx, cancel := context.WithTimeout(ctx, dialTimeout)
	defer cancel()
	var dialer net.Dialer
	network, address := dialTarget(p.target)
	upstream, err := dialer.DialContext(dialCtx, network, address)
	if err != nil {
		return open, errors.Join(fmt.Errorf("proxy dial %s: %w", p.target, err), closeConn(client))
	}
	p.workers.Add(pipesPerLink)
	go p.pipe(client, upstream)
	go p.pipe(upstream, client)
	return append(open, client, upstream), nil
}

func (p *Proxy) pipe(
	to net.Conn,
	from net.Conn,
) {
	defer p.workers.Done()
	_, copyErr := io.Copy(to, from)
	err := errors.Join(expectedClose(copyErr), closeConn(to), closeConn(from))
	select {
	case p.finished <- err:
	case <-p.done:
	}
}

func drain(
	incoming <-chan net.Conn,
) error {
	var failures []error
	for conn := range incoming {
		failures = append(failures, closeConn(conn))
	}
	return errors.Join(failures...)
}

func closeAll(
	conns []net.Conn,
) error {
	var failures []error
	for _, conn := range conns {
		failures = append(failures, closeConn(conn))
	}
	return errors.Join(failures...)
}

func closeConn(
	conn net.Conn,
) error {
	return expectedClose(conn.Close())
}

func expectedClose(
	err error,
) error {
	gone := errors.Is(err, net.ErrClosed) || errors.Is(err, syscall.ECONNRESET) || errors.Is(err, syscall.EPIPE)
	if gone {
		return nil
	}
	return err
}

func dialTarget(
	target string,
) (
	network string,
	address string,
) {
	if socket, isUnix := strings.CutPrefix(target, unixScheme); isUnix {
		return unixNetwork, socket
	}
	return tcpNetwork, strings.TrimPrefix(target, httpScheme)
}
