package persistport

import (
	"context"

	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/store/decoration/stored"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/store/decoration/subject"
)

type Scanner interface {
	Scan(
		ctx context.Context,
		scope subject.Scope,
	) (
		[]stored.Entry,
		error,
	)
}
