package inboundcore

import (
	"encoding/json"
	"fmt"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/mapping/internal/mapfield"

	"github.com/char2cs/crowbar/api/internal/engine/agent/descriptor"
)

const jsonHookFormat = "json"

func decodeHook(
	d *descriptor.Descriptor,
	raw []byte,
	channel descriptor.Channel,
) (
	decoded map[string]any,
	err error,
) {
	format := d.HookFormat()
	if format != jsonHookFormat && channel != descriptor.ChannelAPI {
		return nil, fmt.Errorf("%w %q on %q", ErrUnsupportedFormat, format, d.ID)
	}
	if len(raw) == 0 {
		return map[string]any{}, nil
	}
	if err := json.Unmarshal(raw, &decoded); err != nil {
		return nil, fmt.Errorf("agents: parse hook payload for %q: %w", d.ID, err)
	}
	return decoded, nil
}

func ownsConversation(
	d *descriptor.Descriptor,
	decoded map[string]any,
) (
	field string,
	owned bool,
) {
	for _, required := range d.RequiredPayloadFields() {
		paths := descriptor.Paths(required)
		if mapfield.Present(decoded, paths) && mapfield.String(decoded, paths) == "" {
			return required, false
		}
	}
	return "", true
}
