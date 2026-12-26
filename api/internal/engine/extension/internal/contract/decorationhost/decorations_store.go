package decorationhost

import (
	"context"

	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/store/decoration/stored"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/store/decoration/subject"
)

type DecorationsStore interface {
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
