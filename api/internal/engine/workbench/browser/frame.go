package browser

import "encoding/json"

const (
	frameRequest  = "request"
	frameResponse = "response"
	frameTabs     = "tabs"
)

type frame struct {
	Type   string            `json:"type"`
	ID     string            `json:"id"`
	OK     bool              `json:"ok"`
	Result json.RawMessage   `json:"result"`
	Error  string            `json:"error"`
	Tabs   []json.RawMessage `json:"tabs"`
}

func decodeFrame(raw []byte) (
	decoded frame,
	ok bool,
) {
	if json.Unmarshal(raw, &decoded) != nil {
		return frame{}, false
	}
	return decoded, true
}

func encodeRequest(
	id string,
	threadID string,
	op string,
	tabID string,
	args json.RawMessage,
) (
	payload []byte,
	err error,
) {
	return json.Marshal(map[string]any{
		"type":   frameRequest,
		"id":     id,
		"op":     op,
		"chatId": threadID,
		"tab":    tabID,
		"args":   args,
	})
}
