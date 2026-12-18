package storm

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"net/http"
	"os"
	"path/filepath"
	"slices"
	"strings"

	"github.com/char2cs/crowbar/api/tests/flows/client"
	"github.com/char2cs/crowbar/api/tests/flows/engine"
	"github.com/char2cs/crowbar/api/tests/flows/storm/internal/link"
	"github.com/char2cs/crowbar/api/tests/flows/storm/internal/prepare"
	"github.com/char2cs/crowbar/api/tests/flows/storm/internal/route"
	"github.com/char2cs/crowbar/api/tests/flows/storm/internal/scene"
	"github.com/char2cs/crowbar/api/tests/flows/storm/internal/suite"
)

const (
	mcpProtocol      = "2025-06-18"
	mcpSessionHeader = "Mcp-Session-Id"
	configName       = "mcp.json"
	runnersDir       = "runners"
)

var (
	ErrNoRunner  = errors.New("storm: the thread has no live runner")
	ErrMCPRefuse = errors.New("storm: the mcp server refused the request")
	ErrMCPNoTool = errors.New("storm: the mcp server lists no tools")
)

type MCP struct {
	http    *http.Client
	url     string
	token   string
	session string
	last    int
}

func FindRunner(
	ctx context.Context,
	env link.Env,
	world scene.World,
) (
	runner scene.Runner,
	err error,
) {
	request, err := env.Resolver.Resolve(engine.V1, "home.thread.get", map[string]any{"projectId": world.SpaceID, "id": world.ThreadID})
	if err != nil {
		return runner, fmt.Errorf("find runner: %w", err)
	}
	found, err := env.Caller.Do(ctx, request)
	if err != nil {
		return runner, fmt.Errorf("find runner: %w", err)
	}
	var live struct {
		ID string `json:"liveRunnerId"`
	}
	if err = found.Data(&live); err != nil || live.ID == "" {
		return runner, fmt.Errorf("find runner: thread %s: %w", world.ThreadID, ErrNoRunner)
	}
	servers, token, err := injected(env.Home, live.ID)
	if err != nil {
		return runner, err
	}
	return scene.Runner{Segid: live.ID, Token: token, Servers: servers}, nil
}

func injected(
	home string,
	segid string,
) (
	servers []string,
	token string,
	err error,
) {
	var config string
	walkErr := filepath.WalkDir(home, func(
		path string,
		entry fs.DirEntry,
		visitErr error,
	) error {
		if visitErr != nil {
			return visitErr
		}
		if isRunnerConfig(path, entry, segid) {
			config = path
			return fs.SkipAll
		}
		return nil
	})
	if walkErr != nil || config == "" {
		return nil, "", fmt.Errorf("find runner: config of %s: %w", segid, errors.Join(ErrNoRunner, walkErr))
	}
	raw, err := os.ReadFile(filepath.Clean(config))
	if err != nil {
		return nil, "", fmt.Errorf("find runner: %w", err)
	}
	var wired struct {
		Servers map[string]struct {
			Headers map[string]string `json:"headers"`
		} `json:"mcpServers"`
	}
	if err = json.Unmarshal(raw, &wired); err != nil {
		return nil, "", fmt.Errorf("find runner: %w", err)
	}
	for name, server := range wired.Servers {
		token = strings.TrimPrefix(server.Headers["Authorization"], "Bearer ")
		servers = append(servers, name)
	}
	slices.Sort(servers)
	if token == "" {
		return nil, "", fmt.Errorf("find runner: %s carries no token: %w", config, ErrNoRunner)
	}
	return servers, token, nil
}

func OpenMCP(
	ctx context.Context,
	endpoint client.Endpoint,
	runner scene.Runner,
	server string,
) (
	session *MCP,
	err error,
) {
	session = &MCP{http: endpoint.HTTPClient(), url: endpoint.URL("/v1/runners/" + runner.Segid + "/mcp/" + server), token: runner.Token}
	hello := map[string]any{"protocolVersion": mcpProtocol, "capabilities": map[string]any{}, "clientInfo": map[string]any{"name": "storm", "version": "1"}}
	if _, err = session.exchange(ctx, "initialize", hello, session.next()); err != nil {
		return nil, fmt.Errorf("open mcp %s: %w", server, err)
	}
	if _, err = session.exchange(ctx, "notifications/initialized", nil, 0); err != nil {
		return nil, fmt.Errorf("open mcp %s: %w", server, err)
	}
	return session, nil
}

func (m *MCP) Tools(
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

func (m *MCP) Call(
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

func (m *MCP) next() int {
	m.last++
	return m.last
}

func (m *MCP) exchange(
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

func Tools(
	ctx context.Context,
	env link.Env,
	world scene.World,
	runner scene.Runner,
	server string,
) (
	err error,
) {
	endpoint, err := env.Endpoint()
	if err != nil {
		return fmt.Errorf("storm tools %s: %w", server, err)
	}
	session, err := OpenMCP(ctx, endpoint, runner, server)
	if err != nil {
		return fmt.Errorf("storm tools %s: %w", server, err)
	}
	tools, err := session.Tools(ctx)
	if err != nil {
		return fmt.Errorf("storm tools %s: %w", server, err)
	}
	if len(tools) == 0 {
		return fmt.Errorf("storm tools %s: %w", server, ErrMCPNoTool)
	}
	for _, tool := range tools {
		err = errors.Join(err, stormTool(ctx, env, world, session, tool))
	}
	return err
}

func stormTool(
	ctx context.Context,
	env link.Env,
	world scene.World,
	session *MCP,
	tool route.Tool,
) error {
	id := session.next()
	arguments := Arguments(tool.Schema)
	first, err := session.Call(ctx, id, tool.Name, arguments)
	if err != nil {
		return fmt.Errorf("storm tool %s: first call: %w", tool.Name, err)
	}
	stored, err := prepare.Identities(ctx, env, world)
	if err != nil {
		return fmt.Errorf("storm tool %s: %w", tool.Name, err)
	}
	second, err := session.Call(ctx, id, tool.Name, arguments)
	if err != nil {
		return fmt.Errorf("storm tool %s: second call: %w", tool.Name, err)
	}
	again, err := prepare.Identities(ctx, env, world)
	if err != nil {
		return fmt.Errorf("storm tool %s: %w", tool.Name, err)
	}
	return errors.Join(suite.SameStored(tool.Name, stored, again), sameBody(tool.Name, first, second))
}

func sameBody(
	tool string,
	first []byte,
	second []byte,
) error {
	if bytes.Equal(first, second) {
		return nil
	}
	return fmt.Errorf("storm tool %s: first %s, second %s: %w", tool, first, second, link.ErrDiverged)
}

func isRunnerConfig(
	path string,
	entry fs.DirEntry,
	segid string,
) bool {
	dir := filepath.Dir(path)
	inRunnersDir := filepath.Base(filepath.Dir(dir)) == runnersDir
	ownedBySegment := strings.HasPrefix(filepath.Base(dir), segid+"-")
	return !entry.IsDir() && entry.Name() == configName && inRunnersDir && ownedBySegment
}

func Arguments(
	schema map[string]any,
) (
	arguments map[string]any,
) {
	arguments = map[string]any{}
	properties, _ := schema["properties"].(map[string]any)
	required, _ := schema["required"].([]any)
	for _, name := range required {
		key, _ := name.(string)
		property, _ := properties[key].(map[string]any)
		arguments[key] = sample(property)
	}
	return arguments
}

func sample(
	property map[string]any,
) any {
	if options, ok := property["enum"].([]any); ok && len(options) > 0 {
		return options[0]
	}
	switch property["type"] {
	case "integer", "number":
		if minimum, ok := property["minimum"].(float64); ok {
			return minimum
		}
		return 1
	case "boolean":
		return false
	case "array":
		return []any{}
	case "object":
		return map[string]any{}
	}
	return "storm"
}
