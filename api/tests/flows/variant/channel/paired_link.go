package channel

import (
	"context"
	"errors"
	"fmt"
	"path/filepath"
	"slices"
	"sync"
	"time"

	"github.com/char2cs/crowbar/api/tests/flows/binding"
	"github.com/char2cs/crowbar/api/tests/flows/client"
	domaincli "github.com/char2cs/crowbar/api/tests/flows/client/cli"
	"github.com/char2cs/crowbar/api/tests/flows/engine/daemon"
	"github.com/char2cs/crowbar/api/tests/flows/variant/endpoint"
	"github.com/char2cs/crowbar/api/tests/flows/variant/refuse"
)

const (
	StreamCaptureName = "stream.jsonl"
	watchCaptureName  = "watch.jsonl"
	codeArg           = "code"
	developScope      = "projects"
)

type pairedLink struct {
	resolver endpoint.Resolver
	cli      domaincli.CLI
	version  daemon.APIVersion
	locate   func() (string, error)
	certFile string
	captures string
	guard    sync.RWMutex
	paired   *client.Paired
	stream   *client.Stream
	scopes   []string
	rows     KnownRows
	queued   []client.Frame
}

func DialLink(
	ctx context.Context,
	resolver endpoint.Resolver,
	cli domaincli.CLI,
	version daemon.APIVersion,
	locate func() (string, error),
	certFile string,
	captures string,
) (
	link *pairedLink,
	err error,
) {
	link = &pairedLink{
		resolver: resolver,
		cli:      cli,
		version:  version,
		locate:   locate,
		certFile: certFile,
		captures: captures,
		rows:     NewKnownRows(),
	}
	if link.paired, link.stream, err = link.connect(ctx); err != nil {
		return nil, err
	}
	return link, nil
}

func (l *pairedLink) Do(
	ctx context.Context,
	request binding.Request,
) (
	client.Response,
	error,
) {
	l.guard.RLock()
	paired := l.paired
	l.guard.RUnlock()
	return paired.Do(ctx, request)
}

func (l *pairedLink) ReadUntil(
	ctx context.Context,
	event string,
	deadline time.Time,
) (
	frame client.Frame,
	err error,
) {
	for {
		if frame, err = l.Read(ctx, deadline); err != nil {
			return client.Frame{}, fmt.Errorf("read until %q: %w", event, err)
		}
		if frame.Is(event) {
			return frame, nil
		}
	}
}

func (l *pairedLink) Read(
	ctx context.Context,
	deadline time.Time,
) (
	client.Frame,
	error,
) {
	if frame, found := l.dequeue(); found {
		return frame, nil
	}
	l.guard.RLock()
	stream := l.stream
	l.guard.RUnlock()
	heard, err := stream.Read(ctx, deadline)
	if err != nil {
		return client.Frame{}, err
	}
	l.guard.Lock()
	defer l.guard.Unlock()
	frames, err := l.rows.Observe(heard)
	if err != nil {
		return client.Frame{}, err
	}
	l.queued = append(l.queued, frames[1:]...)
	return frames[0], nil
}

func (l *pairedLink) dequeue() (
	frame client.Frame,
	found bool,
) {
	l.guard.Lock()
	defer l.guard.Unlock()
	if len(l.queued) == 0 {
		return client.Frame{}, false
	}
	frame, l.queued = l.queued[0], l.queued[1:]
	return frame, true
}

func (l *pairedLink) Reopen(
	ctx context.Context,
) error {
	paired, stream, err := l.connect(ctx)
	if err != nil {
		return fmt.Errorf("reopen link: %w", err)
	}
	l.guard.Lock()
	defer l.guard.Unlock()
	if err = subscribeAll(stream, l.scopes); err != nil {
		paired.Close()
		return errors.Join(fmt.Errorf("reopen link: %w", err), stream.Close())
	}
	previousPaired, previousStream := l.paired, l.stream
	l.paired, l.stream = paired, stream
	l.rows.Resubscribed()
	previousPaired.Close()
	return previousStream.Close()
}

func (l *pairedLink) Subscribe(
	scope string,
) error {
	l.guard.Lock()
	defer l.guard.Unlock()
	if slices.Contains(l.scopes, scope) {
		return nil
	}
	if err := l.stream.Subscribe(scope); err != nil {
		return fmt.Errorf("subscribe %q: %w", scope, err)
	}
	l.scopes = append(l.scopes, scope)
	return nil
}

func subscribeAll(
	stream *client.Stream,
	scopes []string,
) error {
	for _, scope := range scopes {
		if err := stream.Subscribe(scope); err != nil {
			return fmt.Errorf("subscribe %q: %w", scope, err)
		}
	}
	return nil
}

func (l *pairedLink) Watch(
	ctx context.Context,
) (
	*client.Stream,
	error,
) {
	request, err := l.resolver.Resolve(l.version, refuse.ActionStreamOpen, nil)
	if err != nil {
		return nil, fmt.Errorf("watch: %w", err)
	}
	l.guard.RLock()
	paired := l.paired
	l.guard.RUnlock()
	return l.subscribed(ctx, paired, request, watchCaptureName)
}

func (l *pairedLink) subscribed(
	ctx context.Context,
	paired *client.Paired,
	request binding.Request,
	capture string,
) (
	stream *client.Stream,
	err error,
) {
	if stream, err = client.OpenStream(ctx, paired, request, filepath.Join(l.captures, capture)); err != nil {
		return nil, err
	}
	if l.version != daemon.V0 {
		return stream, nil
	}
	if err = stream.Subscribe(developScope); err != nil {
		return nil, errors.Join(err, stream.Close())
	}
	return stream, nil
}

func (l *pairedLink) Close() error {
	l.guard.Lock()
	defer l.guard.Unlock()
	l.paired.Close()
	return l.stream.Close()
}

func (l *pairedLink) connect(
	ctx context.Context,
) (
	paired *client.Paired,
	stream *client.Stream,
	err error,
) {
	address, err := l.locate()
	if err != nil {
		return nil, nil, err
	}
	target, err := client.NewEndpoint(address)
	if err != nil {
		return nil, nil, fmt.Errorf("connect: %w", err)
	}
	target = target.Pinned(l.certFile)
	if paired, err = l.open(ctx, target); err != nil {
		return nil, nil, err
	}
	opened, err := l.resolver.Resolve(l.version, refuse.ActionStreamOpen, nil)
	if err != nil {
		paired.Close()
		return nil, nil, fmt.Errorf("connect: %w", err)
	}
	stream, err = l.subscribed(ctx, paired, opened, StreamCaptureName)
	if err != nil {
		paired.Close()
		return nil, nil, fmt.Errorf("connect: %w", err)
	}
	return paired, stream, nil
}

func (l *pairedLink) open(
	ctx context.Context,
	target client.Endpoint,
) (
	paired *client.Paired,
	err error,
) {
	if l.version == daemon.V0 || target.IsUnix() {
		return client.Local(target), nil
	}
	code, err := domaincli.MintCode(ctx, l.cli)
	if err != nil {
		return nil, fmt.Errorf("connect: %w", err)
	}
	redeem, err := l.resolver.Resolve(l.version, refuse.ActionPairRedeem, map[string]any{codeArg: code})
	if err != nil {
		return nil, fmt.Errorf("connect: %w", err)
	}
	if paired, err = client.Pair(ctx, target, redeem); err != nil {
		return nil, fmt.Errorf("connect: %w", err)
	}
	return paired, nil
}
