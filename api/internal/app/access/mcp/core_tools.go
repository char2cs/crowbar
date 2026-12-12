package mcp

import (
	"context"
	"encoding/json"
	"errors"

	enginemcp "github.com/char2cs/crowbar/api/internal/engine/mcp"
)

type CoreTools struct {
	browser *BrowserTools
	core    *Core
}

func NewCoreTools(
	browser *BrowserTools,
	core *Core,
) *CoreTools {
	return &CoreTools{browser: browser, core: core}
}

func (t *CoreTools) Call(
	ctx context.Context,
	caller DispatchCaller,
	name string,
	args json.RawMessage,
) (
	text string,
	images []enginemcp.Image,
	err error,
) {
	text, images, err = t.browser.Call(ctx, caller, name, args)
	if !errors.Is(err, ErrNotBrowserTool) {
		return text, images, err
	}
	return t.core.Call(ctx, caller, name, args)
}
