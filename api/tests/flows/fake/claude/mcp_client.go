package main

import (
	"bufio"
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"maps"
	"net/http"
	"slices"
	"strings"
)

const (
	protocolVersion      = "2025-06-18"
	clientName           = "fake-claude"
	clientVersion        = "1"
	headerAccept         = "application/json, text/event-stream"
	headerSessionID      = "Mcp-Session-Id"
	contentTypeEvents    = "text/event-stream"
	eventDataPrefix      = "data:"
	methodInitialize     = "initialize"
	methodInitialized    = "notifications/initialized"
	methodToolsList      = "tools/list"
	methodToolsCall      = "tools/call"
	statusMCPRefusedFrom = 400
	maxEventBytes        = 1 << 24
)

var (
	ErrUnknownServer = errors.New("mcp server is not configured")
	ErrUnknownTool   = errors.New("no configured mcp server offers the tool")
	ErrNoReply       = errors.New("mcp server sent no reply to the request")
)

type MCPClient struct {
	config   MCPConfig
	sessions map[string]string
	started  map[string]bool
	lastID   int
}

func NewMCPClient(
	config MCPConfig,
) *MCPClient {
	return &MCPClient{config: config, sessions: map[string]string{}, started: map[string]bool{}}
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
	if _, known := c.config[server]; !known {
		return fmt.Errorf("start %s: %w", server, ErrUnknownServer)
	}
	hello := map[string]any{
		"protocolVersion": protocolVersion,
		"capabilities":    map[string]any{},
		"clientInfo":      map[string]any{"name": clientName, "version": clientVersion},
	}
	if _, err := c.request(ctx, server, methodInitialize, hello); err != nil {
		return err
	}
	c.started[server] = true
	response, err := c.send(ctx, server, rpcMessage{JSONRPC: jsonRPCVersion, Method: methodInitialized})
	if err != nil {
		return err
	}
	return response.Body.Close()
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
	c.lastID++
	id := c.lastID
	response, err := c.send(ctx, server, rpcMessage{JSONRPC: jsonRPCVersion, ID: &id, Method: method, Params: params})
	if err != nil {
		return nil, err
	}
	defer func() { err = errors.Join(err, response.Body.Close()) }()
	if session := response.Header.Get(headerSessionID); session != "" {
		c.sessions[server] = session
	}
	reply, err := readReply(response, id)
	if err != nil {
		return nil, fmt.Errorf("%s on %s: %w", method, server, err)
	}
	if reply.Error != nil {
		return nil, RemoteError{Server: server, Code: reply.Error.Code, Message: reply.Error.Message}
	}
	return reply.Result, nil
}

func (c *MCPClient) send(
	ctx context.Context,
	server string,
	message rpcMessage,
) (
	response *http.Response,
	err error,
) {
	target, known := c.config[server]
	if !known {
		return nil, fmt.Errorf("send to %s: %w", server, ErrUnknownServer)
	}
	body, err := json.Marshal(message)
	if err != nil {
		return nil, fmt.Errorf("send to %s: %w", server, err)
	}
	request, err := http.NewRequestWithContext(ctx, http.MethodPost, target.URL, bytes.NewReader(body))
	if err != nil {
		return nil, fmt.Errorf("send to %s: %w", server, err)
	}
	request.Header.Set(headerContentType, contentTypeJSON)
	request.Header.Set("Accept", headerAccept)
	for name, value := range target.Headers {
		request.Header.Set(name, value)
	}
	if session := c.sessions[server]; session != "" {
		request.Header.Set(headerSessionID, session)
	}
	response, err = http.DefaultClient.Do(request)
	if err != nil {
		return nil, fmt.Errorf("send to %s: %w", server, err)
	}
	if response.StatusCode >= statusMCPRefusedFrom {
		refusal, readErr := io.ReadAll(response.Body)
		refused := HookRefusedError{Route: server, Status: response.StatusCode, Body: strings.TrimSpace(string(refusal))}
		return nil, errors.Join(refused, readErr, response.Body.Close())
	}
	return response, nil
}

func readReply(
	response *http.Response,
	id int,
) (
	reply rpcReply,
	err error,
) {
	if !strings.HasPrefix(response.Header.Get(headerContentType), contentTypeEvents) {
		err = json.NewDecoder(response.Body).Decode(&reply)
		return reply, err
	}
	scanner := bufio.NewScanner(response.Body)
	scanner.Buffer(nil, maxEventBytes)
	for scanner.Scan() {
		data, isData := strings.CutPrefix(scanner.Text(), eventDataPrefix)
		if !isData || json.Unmarshal([]byte(strings.TrimSpace(data)), &reply) != nil {
			continue
		}
		if reply.ID != nil && *reply.ID == id {
			return reply, nil
		}
	}
	return rpcReply{}, errors.Join(ErrNoReply, scanner.Err())
}
