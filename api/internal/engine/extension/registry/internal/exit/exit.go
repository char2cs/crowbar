package exit

import (
	"strings"

	"github.com/char2cs/crowbar/api/internal/engine/extension/registry/internal/manifest"
	"github.com/char2cs/crowbar/api/internal/engine/extension/registry/internal/record"
)

const (
	failure    = 1
	badPackage = 10
)

func rules() []rule {
	return []rule{
		{record.ErrReserved.Error(), record.ExitReserved},
		{record.ErrDowngrade.Error(), record.ExitDowngrade},
		{record.ErrNeedsNewer.Error(), record.ExitNeedsNewer},
		{record.ErrStillOn.Error(), record.ExitStillOn},
		{record.ErrBundled.Error(), record.ExitBundled},
		{record.ErrDigestMismatch.Error(), record.ExitDigestMismatch},
		{manifest.ErrBadPackage.Error(), badPackage},
	}
}

func Of(
	message string,
) int {
	for _, candidate := range rules() {
		if strings.Contains(message, candidate.message) {
			return candidate.exit
		}
	}
	return failure
}
