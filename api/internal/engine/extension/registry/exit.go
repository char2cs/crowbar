package registry

import (
	"strings"

	"github.com/char2cs/crowbar/api/internal/engine/extension/registry/internal/manifest"
	"github.com/char2cs/crowbar/api/internal/engine/extension/registry/internal/record"
)

const (
	exitFailure    = 1
	exitBadPackage = 10
)

func exitRules() []exitRule {
	return []exitRule{
		{record.ErrReserved.Error(), record.ExitReserved},
		{record.ErrDowngrade.Error(), record.ExitDowngrade},
		{record.ErrNeedsNewer.Error(), record.ExitNeedsNewer},
		{record.ErrStillOn.Error(), record.ExitStillOn},
		{record.ErrBundled.Error(), record.ExitBundled},
		{record.ErrDigestMismatch.Error(), record.ExitDigestMismatch},
		{manifest.ErrBadPackage.Error(), exitBadPackage},
	}
}

func ExitOf(
	message string,
) int {
	for _, rule := range exitRules() {
		if strings.Contains(message, rule.message) {
			return rule.exit
		}
	}
	return exitFailure
}
