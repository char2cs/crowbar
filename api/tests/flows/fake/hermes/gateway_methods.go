package hermesfake

import (
	"context"
	"encoding/json"
	"fmt"

	"github.com/char2cs/crowbar/api/tests/flows/fake/hermes/peer"
	"github.com/char2cs/crowbar/api/tests/flows/fake/hermes/rpc"
	"github.com/char2cs/crowbar/api/tests/flows/fake/hermes/session"
	"github.com/char2cs/crowbar/api/tests/flows/fake/hermes/turn"
)

func (g *Gateway) methods() map[string]method {
	return map[string]method{
		rpc.MethodCapabilities:  g.capabilities,
		rpc.MethodModelOptions:  g.modelOptions,
		rpc.MethodSessionCreate: g.create,
		rpc.MethodSessionResume: g.resume,
		rpc.MethodPromptSubmit:  g.submit,
		rpc.MethodInterrupt:     g.Interrupt,
	}
}

func (g *Gateway) capabilities(
	_ *rpc.Conn,
	_ json.RawMessage,
) rpc.Reply {
	return rpc.Reply{Result: map[string]any{}}
}

func (g *Gateway) modelOptions(
	_ *rpc.Conn,
	_ json.RawMessage,
) rpc.Reply {
	return rpc.Reply{Result: map[string]any{
		"provider": rpc.FakeProvider,
		"model":    rpc.FakeModel,
		"providers": []map[string]any{{
			"slug":          rpc.FakeProvider,
			"name":          rpc.FakeProvider,
			"authenticated": true,
			"models":        []string{rpc.FakeModel},
		}},
	}}
}

func (g *Gateway) create(
	_ *rpc.Conn,
	params json.RawMessage,
) rpc.Reply {
	var request session.SessionParams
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
	g.sessions[id] = session.NewSession(id, canonical, servers)
	return rpc.Reply{Result: map[string]any{"session_id": id}}
}

func (g *Gateway) resume(
	_ *rpc.Conn,
	params json.RawMessage,
) rpc.Reply {
	var request session.SessionParams
	if err := json.Unmarshal(params, &request); err != nil {
		return invalid(err)
	}
	canonical, _, err := pinEditor(request.Editor)
	if err != nil {
		return invalid(err)
	}
	found := g.session(request.SessionID)
	if found == nil || found.Editor != canonical {
		return refused()
	}
	return rpc.Reply{Result: map[string]any{"session_id": found.ID}}
}

func (g *Gateway) submit(
	c *rpc.Conn,
	params json.RawMessage,
) rpc.Reply {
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
	generation, admission, started := found.Begin(cancel)
	if !started {
		cancel()
		return rpc.Reply{Fail: &rpc.Failure{Code: rpc.CodeBusy, Message: rpc.ReasonBusy}}
	}
	run := &turn.Turn{
		Gateway:    g,
		Deps:       g.deps,
		Conn:       c,
		Session:    found,
		Generation: generation,
		Admission:  admission,
		Prompt:     request.Text,
	}
	return rpc.Reply{
		Result: map[string]any{"admission_id": admission, "execution_generation": generation},
		After: func() {
			g.workers.Go(func() {
				defer cancel()
				run.Run(turnCtx, g.script.Steps)
			})
		},
	}
}

func (g *Gateway) Interrupt(
	_ *rpc.Conn,
	params json.RawMessage,
) rpc.Reply {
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
	if !found.Interrupt(request.Generation) {
		return rpc.Reply{Fail: &rpc.Failure{Code: rpc.CodeInvalidParams, Message: rpc.ReasonStale}}
	}
	return rpc.Reply{Result: map[string]any{}}
}

func pinEditor(raw json.RawMessage) (
	canonical string,
	servers []peer.Server,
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
		MCPServers []peer.Server `json:"mcp_servers"`
	}
	if err = json.Unmarshal(raw, &block); err != nil {
		return "", nil, fmt.Errorf("decode editor servers: %w", err)
	}
	return string(pinned), block.MCPServers, nil
}

func invalid(err error) rpc.Reply {
	return rpc.Reply{Fail: &rpc.Failure{Code: rpc.CodeInvalidParams, Message: err.Error()}}
}

func refused() rpc.Reply {
	return rpc.Reply{Fail: &rpc.Failure{Code: rpc.CodeSessionRefused, Message: rpc.ReasonPolicyConflict}}
}
