package telemetrymap

import (
	"encoding/json"
	"fmt"

	"github.com/char2cs/crowbar/api/internal/engine/agent/descriptor"
)

func decodeTelemetry(
	format string,
	raw []byte,
) (
	decoded map[string]any,
	err error,
) {
	if format != jsonTelemetryFormat {
		return nil, fmt.Errorf("%w %q", ErrUnsupportedTelemetryFormat, format)
	}
	if len(raw) == 0 {
		return map[string]any{}, nil
	}
	if err = json.Unmarshal(raw, &decoded); err != nil {
		return nil, fmt.Errorf("agents: parse telemetry payload: %w", err)
	}
	return decoded, nil
}

func telemetryFieldMap(declared map[string]string) (out descriptor.FieldMap) {
	out = make(descriptor.FieldMap, len(declared))
	for fact, path := range declared {
		out[fact] = descriptor.Paths(path)
	}
	return out
}
