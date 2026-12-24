package mcp

import (
	"context"
	"encoding/json"
	"errors"

	"github.com/char2cs/crowbar/api/internal/app/access/mcp/internal/browser"
	"github.com/char2cs/crowbar/api/internal/app/access/mcp/internal/caller"
	"github.com/char2cs/crowbar/api/internal/app/access/mcp/internal/core"
	"github.com/char2cs/crowbar/api/internal/app/access/mcp/internal/core/chat"
	"github.com/char2cs/crowbar/api/internal/app/access/mcp/internal/core/usage"
	"github.com/char2cs/crowbar/api/internal/app/access/mcp/internal/port"
	enginemcp "github.com/char2cs/crowbar/api/internal/engine/mcp"
)

type coreTools struct {
	browser port.Core
	core    port.Core
	metrics *usage.Metrics
}

func NewCoreTools(
	tabs browser.Access,
	titles chat.Titles,
	threads chat.Threads,
	logs chat.Logs,
	folders caller.Folders,
) interface {
	port.Core
	LogUsage(
		ctx context.Context,
	)
} {
	metrics := usage.New()
	return &coreTools{browser: browser.New(tabs), core: core.New(titles, threads, logs, folders, metrics), metrics: metrics}
}

func (t *coreTools) LogUsage(
	ctx context.Context,
) {
	t.metrics.Log(ctx)
}

func (t *coreTools) Call(
	ctx context.Context,
	who caller.Caller,
	name string,
	args json.RawMessage,
) (
	text string,
	images []enginemcp.Image,
	err error,
) {
	text, images, err = t.browser.Call(ctx, who, name, args)
	if !errors.Is(err, browser.ErrNotBrowserTool) {
		return text, images, err
	}
	return t.core.Call(ctx, who, name, args)
}
