package decoration

import (
	"context"

	"github.com/char2cs/crowbar/api/internal/domain/extension"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/store/decoration/stored"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/store/decoration/subject"
)

type Store interface {
	Get(
		ctx context.Context,
		key subject.Key,
	) (
		items []stored.Item,
		err error,
	)

	Set(
		ctx context.Context,
		key subject.Key,
		items []stored.Item,
	) error

	Clear(
		ctx context.Context,
		key subject.Key,
	) error

	Advance(
		ctx context.Context,
		space string,
	) (
		revision uint64,
		err error,
	)

	Snapshot(
		ctx context.Context,
		space string,
	) (
		snapshot stored.Snapshot,
		err error,
	)

	CloseSpace(
		ctx context.Context,
		space string,
	) error

	DeleteTarget(
		ctx context.Context,
		space string,
		target subject.Target,
	) error

	DeleteItems(
		ctx context.Context,
		owner extension.ID,
		drop func(key subject.Key, item stored.Item) bool,
	) error

	DeleteExtension(
		ctx context.Context,
		owner extension.ID,
	) error
}
