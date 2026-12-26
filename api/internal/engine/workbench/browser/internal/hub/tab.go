package hub

import (
	"encoding/json"
)

type tab struct {
	threadID string
	raw      json.RawMessage
}

func parseTab(
	raw json.RawMessage,
) (
	id string,
	entry tab,
	ok bool,
) {
	var head struct {
		ID       string `json:"id"`
		ThreadID string `json:"chatId"`
	}
	if json.Unmarshal(raw, &head) != nil {
		return "", tab{}, false
	}
	if head.ID == "" || head.ThreadID == "" {
		return "", tab{}, false
	}
	return head.ID, tab{threadID: head.ThreadID, raw: raw}, true
}
