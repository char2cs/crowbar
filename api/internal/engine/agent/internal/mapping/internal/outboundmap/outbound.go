package outboundmap

import (
	"encoding/json"

	"github.com/char2cs/crowbar/api/internal/engine/agent/descriptor"
)

type Outbound struct {
	descriptor *descriptor.Descriptor
}

func NewOutbound(d *descriptor.Descriptor) Outbound {
	return Outbound{descriptor: d}
}

func (o Outbound) Call(
	canonical string,
	values map[string]string,
) (
	wireEvent string,
	send map[string]string,
	ok bool,
) {
	wireEvent, typed, ok := o.Typed(
		canonical,
		values,
		nil,
	)
	if !ok {
		return "", nil, false
	}
	send, ok = textPayload(typed)
	if !ok {
		return "", nil, false
	}
	return wireEvent, send, true
}

func (o Outbound) Typed(
	canonical string,
	values map[string]string,
	literals OutboundLiterals,
) (
	wireEvent string,
	send map[string]any,
	ok bool,
) {
	event, declared := o.descriptor.Events[canonical]
	if !declared || event.Out.Empty() {
		return "", nil, false
	}
	send, _ = ExpandTree(
		event.Send,
		values,
		literals,
	).(map[string]any)
	if send == nil {
		send = map[string]any{}
	}
	return event.Out.Name(), send, true
}

func textPayload(typed map[string]any) (
	send map[string]string,
	ok bool,
) {
	send = make(map[string]string, len(typed))
	for field, value := range typed {
		text, isText := value.(string)
		if isText {
			send[field] = text
			continue
		}
		raw, err := json.Marshal(value)
		if err != nil {
			return nil, false
		}
		send[field] = string(raw)
	}
	return send, true
}
