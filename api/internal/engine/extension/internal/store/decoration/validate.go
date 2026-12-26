package decoration

import (
	"encoding/json"
	"fmt"

	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/model/fault"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/model/quota"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/store/decoration/stored"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/store/decoration/subject"
)

func validate(
	key subject.Key,
	items []stored.Item,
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
	if len(payload) > quota.MaxDecorationBytes {
		return nil, fault.Invalid{Reason: fmt.Sprintf("entry is %d bytes, over %d", len(payload), quota.MaxDecorationBytes)}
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
	items []stored.Item,
) error {
	want, _ := surfaceKind(surface)
	for _, item := range items {
		if item.Kind != want {
			return fault.Invalid{Reason: fmt.Sprintf("surface %q takes %s items, not %s", surface, want, item.Kind)}
		}
	}
	return nil
}

const (
	SurfaceRowSubtitle    = "row.subtitle"
	SurfaceRowBadges      = "row.badges"
	SurfaceThreadChips    = "thread-header.chips"
	SurfaceThreadNotices  = "thread.notices"
	surfaceRowActions     = "row.actions"
	surfaceSpaceActions   = "space.actions"
	surfaceComposerAction = "composer.actions"
)

func surfaceKind(
	surface string,
) (
	subject.Kind,
	bool,
) {
	switch surface {
	case SurfaceRowSubtitle:
		return subject.KindSubtitle, true
	case SurfaceRowBadges:
		return subject.KindBadge, true
	case SurfaceThreadChips:
		return subject.KindChip, true
	case SurfaceThreadNotices:
		return subject.KindNotice, true
	case surfaceRowActions, surfaceSpaceActions, surfaceComposerAction:
		return subject.KindActions, true
	}
	return "", false
}
