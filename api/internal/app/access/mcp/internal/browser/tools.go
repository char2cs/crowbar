package browser

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"strconv"
	"strings"

	internalcaller "github.com/char2cs/crowbar/api/internal/app/access/mcp/internal/caller"
	enginemcp "github.com/char2cs/crowbar/api/internal/engine/mcp"
)

const (
	browserTabsTool    = "browser_tabs"
	browserResolveTool = "browser_resolve"
	browserOKText      = "ok"
)

var ErrNotBrowserTool = errors.New("mcp: not a browser tool")

type Tools interface {
	Call(
		ctx context.Context,
		who internalcaller.Caller,
		name string,
		args json.RawMessage,
	) (
		text string,
		images []enginemcp.Image,
		err error,
	)
}

type tools struct {
	access Access
	specs  map[string]browserSpec
}

func New(
	access Access,
) Tools {
	return &tools{access: access, specs: browserSpecs()}
}

func (b *tools) Call(
	ctx context.Context,
	caller internalcaller.Caller,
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

func (b *tools) run(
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

const (
	browserWaitTool      = "browser_wait"
	browserDefaultWaitMs = 10_000
	browserMaxWaitMs     = 30_000
)

func browserClampWait(
	raw json.RawMessage,
) (
	clamped json.RawMessage,
) {
	var ms int
	if json.Unmarshal(raw, &ms) != nil || ms <= 0 {
		ms = browserDefaultWaitMs
	}
	return json.RawMessage(strconv.Itoa(min(ms, browserMaxWaitMs)))
}
