package contract

import (
	"encoding/json"
	"fmt"

	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/model/fault"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/store/decoration"
	wittypes "github.com/char2cs/crowbar/api/internal/engine/extension/runtime/wit/types"
)

const (
	unknownDecoration = "decoration has an unknown shape"
	storedUnreadable  = "stored decoration %s: %w"
)

func decorationItem(
	item wittypes.Decoration,
) (
	converted decoration.Item,
	err error,
) {
	kind, payload, err := decorationPayload(item)
	if err != nil {
		return converted, err
	}
	data, err := json.Marshal(payload)
	if err != nil {
		return converted, fmt.Errorf("contract: encode %s decoration: %w", kind, err)
	}
	return decoration.Item{Kind: kind, Data: data}, nil
}

func decorationPayload(
	item wittypes.Decoration,
) (
	kind decoration.Kind,
	payload any,
	err error,
) {
	switch value := item.(type) {
	case wittypes.DecorationSubtitle:
		return decoration.KindSubtitle, value.Value, nil
	case wittypes.DecorationBadge:
		return decoration.KindBadge, value.Value, nil
	case wittypes.DecorationChip:
		return decoration.KindChip, value.Value, nil
	case wittypes.DecorationNotice:
		return decoration.KindNotice, value.Value, nil
	case wittypes.DecorationActions:
		return decoration.KindActions, value.Value, nil
	}
	return "", nil, fault.Invalid{Reason: unknownDecoration}
}

func storedDecoration(
	item decoration.Item,
) (
	restored wittypes.Decoration,
	err error,
) {
	switch item.Kind {
	case decoration.KindSubtitle:
		return restore[wittypes.Subtitle](item, func(v wittypes.Subtitle) wittypes.Decoration { return wittypes.DecorationSubtitle{Value: v} })
	case decoration.KindBadge:
		return restore[wittypes.Badge](item, func(v wittypes.Badge) wittypes.Decoration { return wittypes.DecorationBadge{Value: v} })
	case decoration.KindChip:
		return restore[wittypes.Chip](item, func(v wittypes.Chip) wittypes.Decoration { return wittypes.DecorationChip{Value: v} })
	case decoration.KindNotice:
		return restore[wittypes.Notice](item, func(v wittypes.Notice) wittypes.Decoration { return wittypes.DecorationNotice{Value: v} })
	case decoration.KindActions:
		return restore[[]wittypes.ActionState](item, func(v []wittypes.ActionState) wittypes.Decoration { return wittypes.DecorationActions{Value: v} })
	}
	return nil, fmt.Errorf(storedUnreadable, item.Kind, fault.Invalid{Reason: unknownDecoration})
}

func restore[T any](
	item decoration.Item,
	wrap func(T) wittypes.Decoration,
) (
	restored wittypes.Decoration,
	err error,
) {
	var value T
	if err = json.Unmarshal(item.Data, &value); err != nil {
		return nil, fmt.Errorf(storedUnreadable, item.Kind, err)
	}
	return wrap(value), nil
}
