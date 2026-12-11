package mcp

import "encoding/json"

type dispatchFrame struct {
	Method string          `json:"method"`
	ID     json.RawMessage `json:"id"`
}
