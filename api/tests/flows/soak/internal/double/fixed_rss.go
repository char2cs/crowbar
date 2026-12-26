package double

import (
	"context"

	"github.com/char2cs/crowbar/api/tests/flows/soak/internal/sampler"
)

func FixedRSS(
	kib int64,
	err error,
) sampler.RSSReader {
	return func(
		_ context.Context,
		_ int,
	) (
		int64,
		error,
	) {
		return kib, err
	}
}
