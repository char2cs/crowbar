package decoration

import (
	"encoding/json"
	"fmt"

	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/model/ceiling"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/model/fault"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/store/decoration/facet"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/store/decoration/subject"
)

func validate(
	key subject.Key,
	items []facet.Item,
) (
	payload json.RawMessage,
	err error,
) {
	if err = validateKey(key); err != nil {
		return nil, err
	}
	if err = validateKinds(key.Surface, items); err != nil {
		return nil, err
	}
	payload, err = json.Marshal(items)
	if err != nil {
		return nil, fmt.Errorf("decoration: encode items: %w", err)
	}
	if len(payload) > ceiling.MaxDecorationBytes {
		return nil, fault.Invalid{Reason: fmt.Sprintf("entry is %d bytes, over %d", len(payload), ceiling.MaxDecorationBytes)}
	}
	return payload, nil
}

func validateKey(
	key subject.Key,
) error {
	targetComplete := key.Space != "" && key.Target.ID != "" && key.Target.Kind.Known()
	if !targetComplete {
		return fault.Invalid{Reason: "target is incomplete"}
	}
	if _, ok := surfaceKind(key.Surface); !ok {
		return fault.Invalid{Reason: fmt.Sprintf("unknown surface %q", key.Surface)}
	}
	return nil
}

func validateKinds(
	surface string,
	items []facet.Item,
) error {
	want, _ := surfaceKind(surface)
	for _, item := range items {
		if item.Kind != want {
			return fault.Invalid{Reason: fmt.Sprintf("surface %q takes %s items, not %s", surface, want, item.Kind)}
		}
	}
	return nil
}
