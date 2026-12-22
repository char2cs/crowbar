package mcp

import (
	"context"
	"fmt"

	"github.com/char2cs/crowbar/api/internal/app/flow/toolset"
	"github.com/char2cs/crowbar/api/internal/app/model/mcpview"
	"github.com/char2cs/crowbar/api/internal/domain/event"
)

const (
	noticeBuffer = 1
	subscriber   = "access-mcp"
	listChange   = `{"jsonrpc":"2.0","method":"notifications/tools/list_changed"}`
)

func (d *Dispatch) Stream(
	ctx context.Context,
	req mcpview.Request,
) (
	notices <-chan []byte,
	err error,
) {
	if _, err = d.runners.Verify(ctx, req.Token, req.Server); err != nil {
		return nil, fmt.Errorf("mcp: verify stream: %w", err)
	}
	notices, leave := d.streams.join(req.Server)
	go func() {
		<-ctx.Done()
		leave()
	}()
	return notices, nil
}

func (d *Dispatch) Start(
	ctx context.Context,
) error {
	if err := d.bus.Subscribe(ctx, subscriber, map[string]int64{}, d.onChange); err != nil {
		return fmt.Errorf("mcp: subscribe: %w", err)
	}
	return nil
}

func (d *Dispatch) onChange(
	_ context.Context,
	fact event.Fact,
) error {
	if fact.Name != event.ExtensionChanged {
		return nil
	}
	d.streams.announce(toolset.CoreServer+"_"+fact.Target, []byte(listChange))
	return nil
}

func (s *streamRegistry) join(
	server string,
) (
	notices <-chan []byte,
	leave func(),
) {
	channel := make(chan []byte, noticeBuffer)
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.open[server] == nil {
		s.open[server] = map[chan []byte]struct{}{}
	}
	s.open[server][channel] = struct{}{}
	return channel, func() { s.leave(server, channel) }
}

func (s *streamRegistry) leave(
	server string,
	channel chan []byte,
) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if _, joined := s.open[server][channel]; !joined {
		return
	}
	delete(s.open[server], channel)
	if len(s.open[server]) == 0 {
		delete(s.open, server)
	}
	close(channel)
}

func (s *streamRegistry) announce(
	server string,
	notice []byte,
) {
	s.mu.Lock()
	defer s.mu.Unlock()
	for channel := range s.open[server] {
		select {
		case channel <- notice:
		default:
		}
	}
}
