package decorationhost

import (
	"encoding/json"
	"fmt"

	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/model/fault"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/store/decoration/facet"
	"github.com/char2cs/crowbar/api/internal/engine/extension/runtime"
)

const (
	unknownDecoration = "decoration has an unknown shape"
	storedUnreadable  = "stored decoration %s: %w"
)

func decorationItem(
	item runtime.Decoration,
) (
	converted facet.Item,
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
	return facet.Item{Kind: kind, Data: data}, nil
}

func decorationPayload(
	item runtime.Decoration,
) (
	kind facet.Kind,
	payload any,
	err error,
) {
	switch value := item.(type) {
	case runtime.DecorationSubtitle:
		return facet.KindSubtitle, value.Value, nil
	case runtime.DecorationBadge:
		return facet.KindBadge, value.Value, nil
	case runtime.DecorationChip:
		return facet.KindChip, value.Value, nil
	case runtime.DecorationNotice:
		return facet.KindNotice, value.Value, nil
	case runtime.DecorationActions:
		return facet.KindActions, value.Value, nil
	}
	return "", nil, fault.Invalid{Reason: unknownDecoration}
}

func storedDecoration(
	item facet.Item,
) (
	restored runtime.Decoration,
	err error,
) {
	switch item.Kind {
	case facet.KindSubtitle:
		return restore[runtime.Subtitle](item, func(v runtime.Subtitle) runtime.Decoration { return runtime.DecorationSubtitle{Value: v} })
	case facet.KindBadge:
		return restore[runtime.Badge](item, func(v runtime.Badge) runtime.Decoration { return runtime.DecorationBadge{Value: v} })
	case facet.KindChip:
		return restore[runtime.Chip](item, func(v runtime.Chip) runtime.Decoration { return runtime.DecorationChip{Value: v} })
	case facet.KindNotice:
		return restore[runtime.Notice](item, func(v runtime.Notice) runtime.Decoration { return runtime.DecorationNotice{Value: v} })
	case facet.KindActions:
		return restore[[]runtime.ActionState](item, func(v []runtime.ActionState) runtime.Decoration { return runtime.DecorationActions{Value: v} })
	}
	return nil, fmt.Errorf(storedUnreadable, item.Kind, fault.Invalid{Reason: unknownDecoration})
}

func restore[T any](
	item facet.Item,
	wrap func(T) runtime.Decoration,
) (
	restored runtime.Decoration,
	err error,
) {
	var value T
	if err = json.Unmarshal(item.Data, &value); err != nil {
		return nil, fmt.Errorf(storedUnreadable, item.Kind, err)
	}
	return wrap(value), nil
}
