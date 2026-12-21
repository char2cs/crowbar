package hookdoc

import (
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/mapping/internal/mapfield"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/mapping/internal/mapvalue"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/canonical"
)

func BuildDelta(payload Payload) *canonical.MessageDelta {
	index, _ := mapvalue.Int(payload.Decoded, payload.Fields["index"])
	final, _ := mapfield.Bool(payload.Decoded, payload.Fields["final"])
	return &canonical.MessageDelta{
		TurnID:    payload.Get("turn_id"),
		MessageID: payload.Get("message_id"),
		Index:     index,
		Sequenced: len(payload.Fields["index"]) > 0,
		Final:     final,
		Text:      payload.Get("text"),
	}
}
