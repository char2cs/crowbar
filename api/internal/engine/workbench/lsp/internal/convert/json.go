package convert

import "encoding/json"

func isNull(
	raw json.RawMessage,
) bool {
	return len(raw) == 0 || string(raw) == "null"
}

func decodes(
	raw json.RawMessage,
	target any,
) bool {
	return json.Unmarshal(raw, target) == nil
}

func marshalOr(
	value any,
	fallback json.RawMessage,
) json.RawMessage {
	out, err := json.Marshal(value)
	if err != nil {
		return fallback
	}
	return out
}
