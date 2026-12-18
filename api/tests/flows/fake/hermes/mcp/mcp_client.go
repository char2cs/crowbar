package mcp

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"strings"
	"sync"

	"github.com/char2cs/crowbar/api/tests/flows/fake/hermes/peer"
	"github.com/char2cs/crowbar/api/tests/flows/fake/hermes/rpc"
)

const (
	mcpInitialize  = "initialize"
	mcpInitialized = "notifications/initialized"
	mcpListTools   = "tools/list"
	mcpCallTool    = "tools/call"
)

var ErrMCPFailure = errors.New("hermes: relay answered an error")

type McpClient struct {
	peer   peer.Peer
	mu     sync.Mutex
	nextID int
}

func OpenMCP(
	ctx context.Context,
	peer peer.Peer,
) (
	client *McpClient,
	err error,
) {
	client = &McpClient{peer: peer}
	_, err = client.call(ctx, mcpInitialize, map[string]any{
		"protocolVersion": rpc.McpProtocolVersion,
		"capabilities":    map[string]any{},
		"clientInfo":      map[string]any{"name": rpc.McpClientName, "version": rpc.McpClientVersion},
	})
	if err != nil {
		return nil, errors.Join(err, peer.Close())
	}
	notice, err := json.Marshal(map[string]any{"jsonrpc": rpc.JsonRPCVersion, "method": mcpInitialized})
	if err != nil {
		return nil, errors.Join(fmt.Errorf("encode initialized: %w", err), peer.Close())
	}
	if err = peer.Send(notice); err != nil {
		return nil, errors.Join(err, peer.Close())
	}
	return client, nil
}

func (c *McpClient) Tools(ctx context.Context) (
	names []string,
	err error,
) {
	raw, err := c.call(ctx, mcpListTools, map[string]any{})
	if err != nil {
		return nil, err
	}
	var listed struct {
		Tools []struct {
			Name string `json:"name"`
		} `json:"tools"`
	}
	if err = json.Unmarshal(raw, &listed); err != nil {
		return nil, fmt.Errorf("decode tools list: %w", err)
	}
	for _, tool := range listed.Tools {
		names = append(names, tool.Name)
	}
	return names, nil
}

func (c *McpClient) Invoke(
	ctx context.Context,
	tool string,
	arguments map[string]any,
) (
	text string,
	err error,
) {
	raw, err := c.call(ctx, mcpCallTool, map[string]any{"name": tool, "arguments": arguments})
	if err != nil {
		return "", err
	}
	var content mcpContent
	if err = json.Unmarshal(raw, &content); err != nil {
		return "", fmt.Errorf("decode tool result: %w", err)
	}
	parts := make([]string, 0, len(content.Content))
	for _, part := range content.Content {
		parts = append(parts, part.Text)
	}
	return strings.Join(parts, "\n"), nil
}

func (c *McpClient) call(
	ctx context.Context,
	method string,
	params any,
) (
	result json.RawMessage,
	err error,
) {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.nextID++
	id := fmt.Sprint(c.nextID)
	request, err := json.Marshal(map[string]any{"jsonrpc": rpc.JsonRPCVersion, "id": c.nextID, "method": method, "params": params})
	if err != nil {
		return nil, fmt.Errorf("encode %s: %w", method, err)
	}
	if err = c.peer.Send(request); err != nil {
		return nil, err
	}
	return c.await(ctx, method, id)
}

func (c *McpClient) await(
	ctx context.Context,
	method string,
	id string,
) (
	result json.RawMessage,
	err error,
) {
	for {
		line, err := c.peer.Receive(ctx)
		if err != nil {
			return nil, fmt.Errorf("await %s: %w", method, err)
		}
		var response mcpResponse
		if json.Unmarshal(line, &response) != nil || string(response.ID) != id {
			continue
		}
		if response.Error != nil {
			return nil, fmt.Errorf("%s: %s: %w", method, response.Error.Message, ErrMCPFailure)
		}
		return response.Result, nil
	}
}

func (c *McpClient) Close() error {
	return c.peer.Close()
}
