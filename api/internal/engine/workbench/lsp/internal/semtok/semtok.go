package semtok

import (
	"encoding/json"

	"github.com/char2cs/crowbar/api/internal/engine/workbench/lsp/internal/semtok/internal/legend"
	"github.com/char2cs/crowbar/api/internal/engine/workbench/lsp/internal/semtok/internal/wire"
)

func FromCapabilities(
	raw json.RawMessage,
) Support {
	var caps wire.Capabilities
	if err := json.Unmarshal(raw, &caps); err != nil || caps.Provider == nil {
		return Support{}
	}
	provider := caps.Provider
	full, delta := parseFull(provider.Full)
	return Support{
		full:   full,
		delta:  delta,
		rng:    enabled(provider.Range),
		types:  legend.TypeTable(provider.Legend.TokenTypes),
		modMap: legend.ModifierTable(provider.Legend.TokenModifiers),
	}
}

func enabled(
	raw json.RawMessage,
) bool {
	if len(raw) == 0 {
		return false
	}
	var flag bool
	if err := json.Unmarshal(raw, &flag); err == nil {
		return flag
	}
	var obj map[string]json.RawMessage
	return json.Unmarshal(raw, &obj) == nil && obj != nil
}

func parseFull(
	raw json.RawMessage,
) (
	full bool,
	delta bool,
) {
	if !enabled(raw) {
		return false, false
	}
	var options struct {
		Delta bool `json:"delta"`
	}
	if err := json.Unmarshal(raw, &options); err == nil {
		return true, options.Delta
	}
	return true, false
}

func TokenTypes() []string {
	return legend.TokenTypes()
}

func TokenModifiers() []string {
	return legend.TokenModifiers()
}
