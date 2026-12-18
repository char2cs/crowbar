package mcp

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"

	"github.com/char2cs/crowbar/api/tests/flows/client"
	"github.com/char2cs/crowbar/api/tests/flows/storm/internal/route"
	"github.com/char2cs/crowbar/api/tests/flows/storm/internal/scene"
)

const (
	mcpProtocol      = "2025-06-18"
	mcpSessionHeader = "Mcp-Session-Id"
)

var ErrMCPRefuse = errors.New("storm: the mcp server refused the request")

type Session struct {
	http    *http.Client
	url     string
	token   string
	session string
	last    int
}

func Open(
	ctx context.Context,
	endpoint client.Endpoint,
	runner scene.Runner,
	server string,
) (
	session *Session,
	err error,
) {
	session = &Session{http: endpoint.HTTPClient(), url: endpoint.URL("/v1/runners/" + runner.Segid + "/mcp/" + server), token: runner.Token}
	hello := map[string]any{"protocolVersion": mcpProtocol, "capabilities": map[string]any{}, "clientInfo": map[string]any{"name": "storm", "version": "1"}}
	if _, err = session.exchange(ctx, "initialize", hello, session.next()); err != nil {
		return nil, fmt.Errorf("open mcp %s: %w", server, err)
	}
	if _, err = session.exchange(ctx, "notifications/initialized", nil, 0); err != nil {
		return nil, fmt.Errorf("open mcp %s: %w", server, err)
	}
	return session, nil
}

func (m *Session) Tools(
	ctx context.Context,
) (
	tools []route.Tool,
	err error,
) {
	var cursor string
	for {
		params := map[string]any{}
		if cursor != "" {
			params["cursor"] = cursor
		}
		body, listErr := m.exchange(ctx, "tools/list", params, m.next())
		if listErr != nil {
			return nil, fmt.Errorf("list mcp tools: %w", listErr)
		}
		var page struct {
			Result struct {
				Tools  []route.Tool `json:"tools"`
				Cursor string       `json:"nextCursor"`
			} `json:"result"`
		}
		if err = json.Unmarshal(body, &page); err != nil {
			return nil, fmt.Errorf("list mcp tools: %w", err)
		}
		tools = append(tools, page.Result.Tools...)
		if cursor = page.Result.Cursor; cursor == "" {
			return tools, nil
		}
	}
}

func (m *Session) Call(
	ctx context.Context,
	id int,
	tool string,
	arguments map[string]any,
) (
	body []byte,
	err error,
) {
	return m.exchange(ctx, "tools/call", map[string]any{"name": tool, "arguments": arguments}, id)
}

func (m *Session) next() int {
	m.last++
	return m.last
}

func (m *Session) exchange(
	ctx context.Context,
	method string,
	params map[string]any,
	id int,
) (
	body []byte,
	err error,
) {
	message := map[string]any{"jsonrpc": "2.0", "method": method}
	if params != nil {
		message["params"] = params
	}
	if id != 0 {
		message["id"] = id
	}
	raw, err := json.Marshal(message)
	if err != nil {
		return nil, fmt.Errorf("mcp %s: %w", method, err)
	}
	request, err := http.NewRequestWithContext(ctx, http.MethodPost, m.url, bytes.NewReader(raw))
	if err != nil {
		return nil, fmt.Errorf("mcp %s: %w", method, err)
	}
	request.Header.Set("Content-Type", "application/json")
	request.Header.Set("Accept", "application/json, text/event-stream")
	request.Header.Set("Authorization", "Bearer "+m.token)
	if m.session != "" {
		request.Header.Set(mcpSessionHeader, m.session)
	}
	response, err := m.http.Do(request)
	if err != nil {
		return nil, fmt.Errorf("mcp %s: %w", method, err)
	}
	defer func() { err = errors.Join(err, response.Body.Close()) }()
	if body, err = io.ReadAll(response.Body); err != nil {
		return nil, fmt.Errorf("mcp %s: %w", method, err)
	}
	if response.StatusCode >= http.StatusBadRequest {
		return nil, fmt.Errorf("mcp %s: status %d %s: %w", method, response.StatusCode, body, ErrMCPRefuse)
	}
	if session := response.Header.Get(mcpSessionHeader); session != "" {
		m.session = session
	}
	return body, nil
}
