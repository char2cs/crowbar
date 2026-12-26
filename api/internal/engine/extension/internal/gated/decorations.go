package gated

import (
	"context"

	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/gate"

	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/contract/decorationhost"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/store/decoration/stored"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/store/decoration/subject"
)

type decorations struct {
	decorationhost.DecorationsStore
	gate gate.Gate
}

func NewDecorations(
	through gate.Gate,
	store decorationhost.DecorationsStore,
) decorationhost.DecorationsStore {
	return &decorations{DecorationsStore: store, gate: through}
}

func (d *decorations) Set(
	ctx context.Context,
	key subject.Key,
	items []stored.Item,
) error {
	return d.gate.Write(key.Owner, func() error {
		return d.DecorationsStore.Set(ctx, key, items)
	})
}

func (d *decorations) Clear(
	ctx context.Context,
	key subject.Key,
) error {
	return d.gate.Write(key.Owner, func() error {
		return d.DecorationsStore.Clear(ctx, key)
	})
}
