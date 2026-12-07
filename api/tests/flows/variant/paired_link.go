package variant

import (
	"context"
	"fmt"
	"path/filepath"
	"sync"
	"time"

	"github.com/char2cs/crowbar/api/tests/flows/binding"
	"github.com/char2cs/crowbar/api/tests/flows/client"
	"github.com/char2cs/crowbar/api/tests/flows/engine"
	"github.com/char2cs/crowbar/api/tests/flows/fault"
)

const (
	streamCaptureName = "stream.jsonl"
	watchCaptureName  = "watch.jsonl"
	codeArg           = "code"
)

type pairedLink struct {
	resolver Resolver
	cli      client.CLI
	version  engine.APIVersion
	host     *fault.Host
	captures string
	guard    sync.RWMutex
	paired   *client.Paired
	stream   *client.Stream
}

func dialLink(
	ctx context.Context,
	resolver Resolver,
	cli client.CLI,
	version engine.APIVersion,
	host *fault.Host,
	captures string,
) (
	link *pairedLink,
	err error,
) {
	link = &pairedLink{
		resolver: resolver,
		cli:      cli,
		version:  version,
		host:     host,
		captures: captures,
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
	client.Frame,
	error,
) {
	l.guard.RLock()
	stream := l.stream
	l.guard.RUnlock()
	return stream.ReadUntil(ctx, event, deadline)
}

func (l *pairedLink) Reopen(
	ctx context.Context,
) error {
	paired, stream, err := l.connect(ctx)
	if err != nil {
		return fmt.Errorf("reopen link: %w", err)
	}
	l.guard.Lock()
	previousPaired, previousStream := l.paired, l.stream
	l.paired, l.stream = paired, stream
	l.guard.Unlock()
	previousPaired.Close()
	return previousStream.Close()
}

func (l *pairedLink) Watch(
	ctx context.Context,
) (
	*client.Stream,
	error,
) {
	request, err := l.resolver.Resolve(l.version, ActionStreamOpen, nil)
	if err != nil {
		return nil, fmt.Errorf("watch: %w", err)
	}
	l.guard.RLock()
	paired := l.paired
	l.guard.RUnlock()
	return client.OpenStream(ctx, paired, request, filepath.Join(l.captures, watchCaptureName))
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
	address, err := addressOf(l.host)
	if err != nil {
		return nil, nil, err
	}
	endpoint, err := client.NewEndpoint(address)
	if err != nil {
		return nil, nil, fmt.Errorf("connect: %w", err)
	}
	code, err := client.MintCode(ctx, l.cli)
	if err != nil {
		return nil, nil, fmt.Errorf("connect: %w", err)
	}
	redeem, err := l.resolver.Resolve(l.version, ActionPairRedeem, map[string]any{codeArg: code})
	if err != nil {
		return nil, nil, fmt.Errorf("connect: %w", err)
	}
	if paired, err = client.Pair(ctx, endpoint, redeem); err != nil {
		return nil, nil, fmt.Errorf("connect: %w", err)
	}
	opened, err := l.resolver.Resolve(l.version, ActionStreamOpen, nil)
	if err != nil {
		paired.Close()
		return nil, nil, fmt.Errorf("connect: %w", err)
	}
	stream, err = client.OpenStream(ctx, paired, opened, filepath.Join(l.captures, streamCaptureName))
	if err != nil {
		paired.Close()
		return nil, nil, fmt.Errorf("connect: %w", err)
	}
	return paired, stream, nil
}
