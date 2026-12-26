package mcp

import (
	"context"
	"fmt"

	"github.com/char2cs/crowbar/api/internal/app/flow/toolset"
	"github.com/char2cs/crowbar/api/internal/app/model/mcpview"
	"github.com/char2cs/crowbar/api/internal/domain/event"
)

const (
	subscriber = "access-mcp"
	listChange = `{"jsonrpc":"2.0","method":"notifications/tools/list_changed"}`
)

func (d *dispatch) Stream(
	ctx context.Context,
	req mcpview.Request,
) (
	notices <-chan []byte,
	err error,
) {
	if _, err = d.runners.Verify(ctx, req.Token, req.Server); err != nil {
		return nil, fmt.Errorf("mcp: verify stream: %w", err)
	}
	notices, leave := d.streams.Join(req.Server)
	go func() {
		<-ctx.Done()
		leave()
	}()
	return notices, nil
}

func (d *dispatch) Start(
	ctx context.Context,
) error {
	if err := d.bus.Subscribe(ctx, subscriber, map[string]int64{}, d.onChange); err != nil {
		return fmt.Errorf("mcp: subscribe: %w", err)
	}
	return nil
}

func (d *dispatch) onChange(
	_ context.Context,
	fact event.Fact,
) error {
	if fact.Name != event.ExtensionChanged {
		return nil
	}
	d.streams.Announce(toolset.CoreServer+"_"+fact.Target, []byte(listChange))
	return nil
}
