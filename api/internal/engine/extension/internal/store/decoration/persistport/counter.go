package persistport

import (
	"context"

	"github.com/char2cs/crowbar/api/internal/domain/extension"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/store/decoration/subject"
)

type Counter interface {
	Count(
		ctx context.Context,
		owner extension.ID,
		class subject.Class,
	) (
		int,
		error,
	)
}
