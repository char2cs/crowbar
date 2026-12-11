package mcp

import (
	"encoding/json"
	"strconv"
)

const (
	browserWaitTool      = "browser_wait"
	browserDefaultWaitMs = 10_000
	browserMaxWaitMs     = 30_000
)

func browserClampWait(
	raw json.RawMessage,
) (
	clamped json.RawMessage,
) {
	var ms int
	if json.Unmarshal(raw, &ms) != nil || ms <= 0 {
		ms = browserDefaultWaitMs
	}
	return json.RawMessage(strconv.Itoa(min(ms, browserMaxWaitMs)))
}
