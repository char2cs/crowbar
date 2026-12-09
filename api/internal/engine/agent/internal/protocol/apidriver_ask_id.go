package protocol

import (
	"encoding/json"
	"log/slog"

	"github.com/char2cs/crowbar/api/internal/engine/agent/descriptor"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/mapping"
)

const apidriverAskIDField = "ask_id"

func (drv *ApidriverDriver) httpAskID(
	canonical string,
	params map[string]any,
) json.RawMessage {
	event := drv.spec.Events[canonical]
	if drv.spec.Runtime.API.Delivery != descriptor.APIDeliveryHTTP || event.ReplyRequest == "" {
		return nil
	}
	raw, err := json.Marshal(map[string]string{
		"request": event.ReplyRequest,
		"id":      apidriverAskIdentifier(event, params),
	})
	if err != nil {
		slog.Warn("apidriver: encode ask id", "provider", drv.spec.ID, "err", err)
		return nil
	}
	return raw
}

func apidriverAskIdentifier(
	event descriptor.EventSpec,
	params map[string]any,
) string {
	if event.API == nil {
		return ""
	}
	id, _ := mapping.Scalar(params, event.API.Map[apidriverAskIDField])
	return id
}
