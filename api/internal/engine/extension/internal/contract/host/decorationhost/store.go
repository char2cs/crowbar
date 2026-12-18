package decorationhost

import (
	"context"

	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/store/decoration/facet"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/store/decoration/subject"
)

type Store interface {
	Get(
		ctx context.Context,
		key subject.Key,
	) (
		items []facet.Item,
		err error,
	)
	Set(
		ctx context.Context,
		key subject.Key,
		items []facet.Item,
	) error
	Clear(
		ctx context.Context,
		key subject.Key,
	) error
}
