package decoration

import (
	"context"

	"github.com/char2cs/crowbar/api/internal/domain/extension"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/store/decoration/persistport"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/store/decoration/stored"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/store/decoration/subject"
	"github.com/char2cs/crowbar/api/internal/engine/extension/port/signal"
)

type Store struct {
	Items interface {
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
	}
	Revisions interface {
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
	}
	Removing interface {
		DeleteTarget(
			ctx context.Context,
			space string,
			target subject.Target,
		) error

		DeleteExtension(
			ctx context.Context,
			owner extension.ID,
		) error
	}
}

func New(
	atomic persistport.Atomic,
	signals signal.Sender,
) Store {
	held := newItemStore(atomic, signals)
	return Store{Items: held, Revisions: held, Removing: held}
}
