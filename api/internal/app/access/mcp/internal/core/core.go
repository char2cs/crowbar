package core

import (
	"context"
	"encoding/json"
	"fmt"

	internalcaller "github.com/char2cs/crowbar/api/internal/app/access/mcp/internal/caller"
	"github.com/char2cs/crowbar/api/internal/app/access/mcp/internal/core/chat"
	"github.com/char2cs/crowbar/api/internal/app/access/mcp/internal/core/scope"
	"github.com/char2cs/crowbar/api/internal/app/access/mcp/internal/core/usage"
	"github.com/char2cs/crowbar/api/internal/app/access/mcp/internal/port"
	"github.com/char2cs/crowbar/api/internal/engine/mcp"
)

const (
	UnknownToolMetric = "<unknown>"
)

type core struct {
	titles  chat.Titles
	threads chat.Threads
	logs    chat.Logs
	folders internalcaller.Folders
	metrics *usage.Metrics
	tools   map[string]tool
}

func New(
	titles chat.Titles,
	threads chat.Threads,
	logs chat.Logs,
	folders internalcaller.Folders,
	metrics *usage.Metrics,
) (
	access port.Core,
) {
	built := &core{
		titles:  titles,
		threads: threads,
		logs:    logs,
		folders: folders,
		metrics: metrics,
	}
	built.tools = map[string]tool{
		toolSetChatTitle: built.setChatTitle,
		toolListFolders:  built.listFolders,
		toolGetChatLog:   built.getChatLog,
	}
	return built
}

func (c *core) Call(
	ctx context.Context,
	caller internalcaller.Caller,
	name string,
	args json.RawMessage,
) (
	text string,
	images []mcp.Image,
	err error,
) {
	run, known := c.tools[name]
	defer func() { c.metrics.Record(c.metricLabel(name), err) }()
	if !known {
		return "", nil, fmt.Errorf("mcp: unknown tool %q", name)
	}
	if len(args) == 0 {
		args = json.RawMessage(internalcaller.EmptyArguments)
	}
	text, err = run(ctx, caller, args)
	return text, nil, err
}

func (c *core) metricLabel(
	name string,
) string {
	if _, ok := c.tools[name]; ok {
		return name
	}
	return UnknownToolMetric
}

func decodeArguments(
	args json.RawMessage,
	into any,
) error {
	if err := json.Unmarshal(args, into); err != nil {
		return fmt.Errorf("mcp: arguments are not valid for this tool: %w", err)
	}
	return nil
}

func (c *core) scopeOf(
	ctx context.Context,
	caller internalcaller.Caller,
) (
	scope.Scope,
	error,
) {
	snapshot, err := c.folders.Tree(ctx, caller.SpaceID)
	if err != nil {
		return scope.Scope{}, fmt.Errorf("mcp: folders of space %s: %w", caller.SpaceID, err)
	}
	return scope.New(snapshot.Tree, caller), nil
}
