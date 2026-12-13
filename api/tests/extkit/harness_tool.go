package extkit

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
)

const (
	relayPath  = "/v1/relays/"
	relayMCP   = "/mcp/"
	rpcVersion = "2.0"
	toolsCall  = "tools/call"
	toolCallID = 1
)

func (s *HarnessSession) CallTool(
	ctx context.Context,
	call HarnessToolCall,
) (
	reply json.RawMessage,
	err error,
) {
	body := map[string]any{
		"token": call.Token,
		"rpc": map[string]any{
			"jsonrpc": rpcVersion,
			"id":      toolCallID,
			"method":  toolsCall,
			"params":  map[string]any{"name": call.Name, "arguments": call.Arguments},
		},
	}
	var out struct {
		RPC json.RawMessage `json:"rpc"`
	}
	if err = s.client.Call(ctx, http.MethodPost, relayPath+call.Relay+relayMCP+call.Server, body, &out); err != nil {
		return nil, fmt.Errorf("call tool %s: %w", call.Name, err)
	}
	return out.RPC, nil
}
