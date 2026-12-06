package hermesfake

import (
	"context"
	"encoding/json"
	"fmt"
)

func (g *Gateway) methods() map[string]method {
	return map[string]method{
		methodCapabilities:  g.capabilities,
		methodModelOptions:  g.modelOptions,
		methodSessionCreate: g.create,
		methodSessionResume: g.resume,
		methodPromptSubmit:  g.submit,
		methodInterrupt:     g.interrupt,
	}
}

func (g *Gateway) capabilities(
	_ *conn,
	_ json.RawMessage,
) reply {
	return reply{result: map[string]any{}}
}

func (g *Gateway) modelOptions(
	_ *conn,
	_ json.RawMessage,
) reply {
	return reply{result: map[string]any{
		"provider": fakeProvider,
		"model":    fakeModel,
		"providers": []map[string]any{{
			"slug":          fakeProvider,
			"name":          fakeProvider,
			"authenticated": true,
			"models":        []string{fakeModel},
		}},
	}}
}

func (g *Gateway) create(
	_ *conn,
	params json.RawMessage,
) reply {
	var request sessionParams
	if err := json.Unmarshal(params, &request); err != nil {
		return invalid(err)
	}
	canonical, servers, err := pinEditor(request.Editor)
	if err != nil {
		return invalid(err)
	}
	g.mu.Lock()
	defer g.mu.Unlock()
	g.created++
	id := fmt.Sprintf("hermes-session-%d", g.created)
	g.sessions[id] = newSession(id, canonical, servers)
	return reply{result: map[string]any{"session_id": id}}
}

func (g *Gateway) resume(
	_ *conn,
	params json.RawMessage,
) reply {
	var request sessionParams
	if err := json.Unmarshal(params, &request); err != nil {
		return invalid(err)
	}
	canonical, _, err := pinEditor(request.Editor)
	if err != nil {
		return invalid(err)
	}
	found := g.session(request.SessionID)
	if found == nil || found.editor != canonical {
		return refused()
	}
	return reply{result: map[string]any{"session_id": found.id}}
}

func (g *Gateway) submit(
	c *conn,
	params json.RawMessage,
) reply {
	var request struct {
		SessionID string `json:"session_id"`
		Text      string `json:"text"`
	}
	if err := json.Unmarshal(params, &request); err != nil {
		return invalid(err)
	}
	found := g.session(request.SessionID)
	if found == nil {
		return refused()
	}
	turnCtx, cancel := context.WithCancel(context.Background())
	generation, admission, started := found.begin(cancel)
	if !started {
		cancel()
		return reply{fail: &failure{Code: codeBusy, Message: reasonBusy}}
	}
	run := &turn{
		gateway:    g,
		conn:       c,
		session:    found,
		generation: generation,
		admission:  admission,
		prompt:     request.Text,
	}
	return reply{
		result: map[string]any{"admission_id": admission, "execution_generation": generation},
		after: func() {
			g.workers.Go(func() {
				defer cancel()
				run.run(turnCtx, g.script.Steps)
			})
		},
	}
}

func (g *Gateway) interrupt(
	_ *conn,
	params json.RawMessage,
) reply {
	var request struct {
		SessionID  string `json:"session_id"`
		Generation string `json:"execution_generation"`
	}
	if err := json.Unmarshal(params, &request); err != nil {
		return invalid(err)
	}
	found := g.session(request.SessionID)
	if found == nil {
		return refused()
	}
	if !found.interrupt(request.Generation) {
		return reply{fail: &failure{Code: codeInvalidParams, Message: reasonStale}}
	}
	return reply{result: map[string]any{}}
}

func pinEditor(raw json.RawMessage) (
	canonical string,
	servers []Server,
	err error,
) {
	if len(raw) == 0 {
		return "null", nil, nil
	}
	var generic any
	if err = json.Unmarshal(raw, &generic); err != nil {
		return "", nil, fmt.Errorf("decode editor: %w", err)
	}
	pinned, err := json.Marshal(generic)
	if err != nil {
		return "", nil, fmt.Errorf("encode editor: %w", err)
	}
	var block struct {
		MCPServers []Server `json:"mcp_servers"`
	}
	if err = json.Unmarshal(raw, &block); err != nil {
		return "", nil, fmt.Errorf("decode editor servers: %w", err)
	}
	return string(pinned), block.MCPServers, nil
}

func invalid(err error) reply {
	return reply{fail: &failure{Code: codeInvalidParams, Message: err.Error()}}
}

func refused() reply {
	return reply{fail: &failure{Code: codeSessionRefused, Message: reasonPolicyConflict}}
}
