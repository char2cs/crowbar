package mcp

import (
	"context"
	"encoding/json"
	"fmt"

	"github.com/char2cs/crowbar/api/internal/app/repository/folder"
	"github.com/char2cs/crowbar/api/internal/engine/mcp"
)

const (
	UnknownCoreToolMetric = "<unknown>"
)

type Core struct {
	titles  CoreTitles
	threads CoreThreads
	logs    CoreChatLogs
	folders folder.Reader
	metrics *CoreMetrics
	tools   map[string]coreTool
}

func NewCore(
	titles CoreTitles,
	threads CoreThreads,
	logs CoreChatLogs,
	folders folder.Reader,
	metrics *CoreMetrics,
) (
	core *Core,
) {
	core = &Core{
		titles:  titles,
		threads: threads,
		logs:    logs,
		folders: folders,
		metrics: metrics,
	}
	core.tools = map[string]coreTool{
		toolSetChatTitle: core.setChatTitle,
		toolListFolders:  core.listFolders,
		toolGetChatLog:   core.getChatLog,
	}
	return core
}

func (c *Core) Call(
	ctx context.Context,
	caller DispatchCaller,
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
		args = json.RawMessage(emptyArguments)
	}
	text, err = run(ctx, caller, args)
	return text, nil, err
}

func (c *Core) metricLabel(
	name string,
) string {
	if _, ok := c.tools[name]; ok {
		return name
	}
	return UnknownCoreToolMetric
}

func decodeCoreArguments(
	args json.RawMessage,
	into any,
) error {
	if err := json.Unmarshal(args, into); err != nil {
		return fmt.Errorf("mcp: arguments are not valid for this tool: %w", err)
	}
	return nil
}
