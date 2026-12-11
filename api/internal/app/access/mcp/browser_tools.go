package mcp

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"strings"

	enginemcp "github.com/char2cs/crowbar/api/internal/engine/mcp"
)

const (
	browserTabsTool    = "browser_tabs"
	browserResolveTool = "browser_resolve"
	browserOKText      = "ok"
)

var ErrNotBrowserTool = errors.New("mcp: not a browser tool")

type BrowserTools struct {
	access BrowserAccess
	specs  map[string]browserSpec
}

func NewBrowserTools(
	access BrowserAccess,
) (
	tools *BrowserTools,
) {
	return &BrowserTools{access: access, specs: browserSpecs()}
}

func (b *BrowserTools) Call(
	ctx context.Context,
	caller DispatchCaller,
	name string,
	args json.RawMessage,
) (
	text string,
	images []enginemcp.Image,
	err error,
) {
	switch name {
	case browserTabsTool:
		return string(b.access.Tabs(caller.ThreadID)), nil, nil
	case browserResolveTool:
		text, err = b.resolve(ctx, caller.ThreadID, args)
		return text, nil, err
	}
	spec, known := b.specs[name]
	if !known {
		return "", nil, ErrNotBrowserTool
	}
	raw, err := b.run(ctx, caller.ThreadID, name, spec, args)
	if err != nil {
		return "", nil, err
	}
	if name == browserScreenshotTool {
		return browserScreenshot(raw)
	}
	return browserText(raw), nil, nil
}

func (b *BrowserTools) run(
	ctx context.Context,
	threadID string,
	name string,
	spec browserSpec,
	args json.RawMessage,
) (
	result json.RawMessage,
	err error,
) {
	fields, err := spec.check(name, args)
	if err != nil {
		return nil, err
	}
	tabID := ""
	if !spec.noTab {
		if tabID, err = b.pickTab(threadID, fields); err != nil {
			return nil, fmt.Errorf("mcp: %s: %w", name, err)
		}
	}
	delete(fields, browserTabField)
	if name == browserWaitTool {
		fields[browserTimeoutField] = browserClampWait(fields[browserTimeoutField])
	}
	forwarded, err := json.Marshal(fields)
	if err != nil {
		return nil, fmt.Errorf("mcp: %s: %w", name, err)
	}
	op := strings.TrimPrefix(name, browserToolPrefix)
	if result, err = b.access.Do(ctx, threadID, op, tabID, forwarded); err != nil {
		return nil, fmt.Errorf("mcp: %s: %w", name, err)
	}
	return result, nil
}

func browserText(
	raw json.RawMessage,
) (
	text string,
) {
	if json.Unmarshal(raw, &text) == nil {
		return text
	}
	if len(raw) == 0 {
		return browserOKText
	}
	return string(raw)
}
