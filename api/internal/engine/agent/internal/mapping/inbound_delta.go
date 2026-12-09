package mapping

import "github.com/char2cs/crowbar/api/internal/engine/agent/internal/model"

func buildDelta(payload inboundHookPayload) *model.MessageDelta {
	index, _ := Int(payload.decoded, payload.fields["index"])
	final, _ := Bool(payload.decoded, payload.fields["final"])
	return &model.MessageDelta{
		TurnID:    payload.get("turn_id"),
		MessageID: payload.get("message_id"),
		Index:     index,
		Sequenced: len(payload.fields["index"]) > 0,
		Final:     final,
		Text:      payload.get("text"),
	}
}
