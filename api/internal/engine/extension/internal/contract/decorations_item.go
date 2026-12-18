package contract

import (
	"encoding/json"
	"fmt"

	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/model"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/store/decoration"
	"github.com/char2cs/crowbar/api/internal/engine/extension/runtime/wit"
)

const (
	unknownDecoration = "decoration has an unknown shape"
	storedUnreadable  = "stored decoration %s: %w"
)

func decorationItem(
	item wit.Decoration,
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
	item wit.Decoration,
) (
	kind decoration.Kind,
	payload any,
	err error,
) {
	switch value := item.(type) {
	case wit.DecorationSubtitle:
		return decoration.KindSubtitle, value.Value, nil
	case wit.DecorationBadge:
		return decoration.KindBadge, value.Value, nil
	case wit.DecorationChip:
		return decoration.KindChip, value.Value, nil
	case wit.DecorationNotice:
		return decoration.KindNotice, value.Value, nil
	case wit.DecorationActions:
		return decoration.KindActions, value.Value, nil
	}
	return "", nil, model.Invalid{Reason: unknownDecoration}
}

func storedDecoration(
	item decoration.Item,
) (
	restored wit.Decoration,
	err error,
) {
	switch item.Kind {
	case decoration.KindSubtitle:
		return restore[wit.Subtitle](item, func(v wit.Subtitle) wit.Decoration { return wit.DecorationSubtitle{Value: v} })
	case decoration.KindBadge:
		return restore[wit.Badge](item, func(v wit.Badge) wit.Decoration { return wit.DecorationBadge{Value: v} })
	case decoration.KindChip:
		return restore[wit.Chip](item, func(v wit.Chip) wit.Decoration { return wit.DecorationChip{Value: v} })
	case decoration.KindNotice:
		return restore[wit.Notice](item, func(v wit.Notice) wit.Decoration { return wit.DecorationNotice{Value: v} })
	case decoration.KindActions:
		return restore[[]wit.ActionState](item, func(v []wit.ActionState) wit.Decoration { return wit.DecorationActions{Value: v} })
	}
	return nil, fmt.Errorf(storedUnreadable, item.Kind, model.Invalid{Reason: unknownDecoration})
}

func restore[T any](
	item decoration.Item,
	wrap func(T) wit.Decoration,
) (
	restored wit.Decoration,
	err error,
) {
	var value T
	if err = json.Unmarshal(item.Data, &value); err != nil {
		return nil, fmt.Errorf(storedUnreadable, item.Kind, err)
	}
	return wrap(value), nil
}
