package mcp

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"maps"
	"slices"

	"github.com/char2cs/crowbar/api/tests/flows/fake/claude/internal/rpc"
)

const (
	protocolVersion   = "2025-06-18"
	clientName        = "fake-claude"
	clientVersion     = "1"
	methodInitialize  = "initialize"
	methodInitialized = "notifications/initialized"
	methodToolsList   = "tools/list"
	methodToolsCall   = "tools/call"
)

var (
	ErrUnknownServer = errors.New("mcp server is not configured")
	ErrUnknownTool   = errors.New("no configured mcp server offers the tool")
)

type MCPClient struct {
	config     rpc.MCPConfig
	transports map[string]rpc.McpTransport
	started    map[string]bool
	lastID     int
}

func NewMCPClient(
	config rpc.MCPConfig,
) *MCPClient {
	return &MCPClient{config: config, transports: map[string]rpc.McpTransport{}, started: map[string]bool{}}
}

func (c *MCPClient) Call(
	ctx context.Context,
	server string,
	tool string,
	arguments map[string]any,
) (
	result json.RawMessage,
	err error,
) {
	if err = c.start(ctx, server); err != nil {
		return nil, err
	}
	return c.request(ctx, server, methodToolsCall, map[string]any{"name": tool, "arguments": arguments})
}

func (c *MCPClient) Owner(
	ctx context.Context,
	tool string,
) (
	server string,
	err error,
) {
	for _, name := range slices.Sorted(maps.Keys(c.config)) {
		if err = c.start(ctx, name); err != nil {
			return "", err
		}
		offered, listErr := c.offers(ctx, name, tool)
		if listErr != nil {
			return "", listErr
		}
		if offered {
			return name, nil
		}
	}
	return "", fmt.Errorf("find owner of %s: %w", tool, ErrUnknownTool)
}

func (c *MCPClient) Close() error {
	var failures []error
	for _, name := range slices.Sorted(maps.Keys(c.transports)) {
		failures = append(failures, c.transports[name].Close())
	}
	return errors.Join(failures...)
}

func (c *MCPClient) offers(
	ctx context.Context,
	server string,
	tool string,
) (
	offered bool,
	err error,
) {
	result, err := c.request(ctx, server, methodToolsList, map[string]any{})
	if err != nil {
		return false, err
	}
	var listing struct {
		Tools []struct {
			Name string `json:"name"`
		} `json:"tools"`
	}
	if err = json.Unmarshal(result, &listing); err != nil {
		return false, fmt.Errorf("list tools of %s: %w", server, err)
	}
	for _, listed := range listing.Tools {
		if listed.Name == tool {
			return true, nil
		}
	}
	return false, nil
}

func (c *MCPClient) start(
	ctx context.Context,
	server string,
) error {
	if c.started[server] {
		return nil
	}
	transport, err := c.transport(ctx, server)
	if err != nil {
		return err
	}
	hello := map[string]any{
		"protocolVersion": protocolVersion,
		"capabilities":    map[string]any{},
		"clientInfo":      map[string]any{"name": clientName, "version": clientVersion},
	}
	if _, err = c.request(ctx, server, methodInitialize, hello); err != nil {
		return err
	}
	c.started[server] = true
	return transport.Notify(ctx, rpc.RpcMessage{JSONRPC: rpc.JsonRPCVersion, Method: methodInitialized})
}

func (c *MCPClient) request(
	ctx context.Context,
	server string,
	method string,
	params any,
) (
	result json.RawMessage,
	err error,
) {
	transport, err := c.transport(ctx, server)
	if err != nil {
		return nil, err
	}
	c.lastID++
	id := c.lastID
	reply, err := transport.Exchange(ctx, id, rpc.RpcMessage{JSONRPC: rpc.JsonRPCVersion, ID: &id, Method: method, Params: params})
	if err != nil {
		return nil, fmt.Errorf("%s on %s: %w", method, server, err)
	}
	if reply.Error != nil {
		return nil, rpc.RemoteError{Server: server, Code: reply.Error.Code, Message: reply.Error.Message}
	}
	return reply.Result, nil
}

func (c *MCPClient) transport(
	ctx context.Context,
	server string,
) (
	transport rpc.McpTransport,
	err error,
) {
	if opened, found := c.transports[server]; found {
		return opened, nil
	}
	target, known := c.config[server]
	if !known {
		return nil, fmt.Errorf("open %s: %w", server, ErrUnknownServer)
	}
	if transport, err = openTransport(ctx, server, target); err != nil {
		return nil, err
	}
	c.transports[server] = transport
	return transport, nil
}

func openTransport(
	ctx context.Context,
	server string,
	target rpc.MCPServer,
) (
	transport rpc.McpTransport,
	err error,
) {
	if target.Command == "" {
		return &httpTransport{name: server, target: target}, nil
	}
	started, err := startStdio(ctx, server, target)
	if err != nil {
		return nil, err
	}
	return started, nil
}
