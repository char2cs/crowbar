package persistport

import (
	"context"

	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/store/decoration/stored"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/store/decoration/subject"
)

type Entries interface {
	Find(
		ctx context.Context,
		key subject.Key,
	) (
		*stored.Entry,
		error,
	)
	Put(
		ctx context.Context,
		entry stored.Entry,
	) error
	Delete(
		ctx context.Context,
		key subject.Key,
	) error
}
